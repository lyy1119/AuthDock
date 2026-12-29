package httpapi

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/lyy1119/AuthDock/internal/store"
)

// The portal is the login page end users see. It is served by the gateway for
// the apex host, and can also run on its own listener (-portal-addr) for
// debugging. Either way it refuses to answer unless the Host matches the
// gateway domain configured in the system settings.

type portalService struct {
	ID       int64  `json:"id"`
	Name     string `json:"name"`
	URL      string `json:"url"`
	Personal bool   `json:"personal"`
}

type portalSessionResponse struct {
	Preferences *portalPreferences `json:"preferences,omitempty"`
	Services    []portalService    `json:"services,omitempty"`
	OK          bool               `json:"ok"`
	User        *userPayload       `json:"user,omitempty"`
	ExpiresAt   string             `json:"expires_at,omitempty"`
	Domain      string             `json:"domain,omitempty"`
	RedirectTo  string             `json:"redirect_to,omitempty"`
	// ReturnToRejected tells the page that a bounce target was present but not
	// acceptable, so it can say so instead of silently staying put.
	ReturnToRejected bool `json:"return_to_rejected,omitempty"`
	// Addresses lists the published services this account can reach, so the
	// success panel is useful even without a bounce target.
	Addresses []string `json:"addresses,omitempty"`
	// Token is the access token for native clients, which send it back as
	// "Authorization: Bearer <token>" instead of keeping a cookie.
	Token string `json:"token,omitempty"`
	// RefreshToken is exchanged at POST /api/token for a fresh pair.
	RefreshToken     string `json:"refresh_token,omitempty"`
	RefreshExpiresAt string `json:"refresh_expires_at,omitempty"`
}

type portalLoginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	// ReturnTo is where the browser should go after a successful login; it is
	// validated against the gateway domain before it is echoed back.
	ReturnTo string `json:"return_to"`
}

// portalGuard enforces the gateway domain check for the portal-only listener.
func (s *server) portalGuard(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		domain, err := s.store.Setting(r.Context(), store.SettingsKeyGatewayDomain)
		if err != nil {
			s.logger.Error("read gateway domain", "err", err)
			s.refusePortal(w, r, "cannot read the gateway domain from the database")
			return
		}
		domain = strings.ToLower(strings.TrimSpace(domain))

		if !s.noDNCheck {
			if domain == "" {
				s.refusePortal(w, r, "the gateway domain is not configured in the system settings")
				return
			}
			if host := requestHost(r); host != domain {
				s.refusePortal(w, r, fmt.Sprintf("host %q does not match the gateway domain %q", host, domain))
				return
			}
		}
		next(w, withGatewayDomain(r, domain))
	}
}

// requestHost returns the host the browser used, preferring X-Forwarded-Host so
// the check still works behind a reverse proxy.
func requestHost(r *http.Request) string {
	host := r.Host
	if forwarded := r.Header.Get("X-Forwarded-Host"); forwarded != "" {
		host = strings.TrimSpace(strings.Split(forwarded, ",")[0])
	}
	if withoutPort, _, err := net.SplitHostPort(host); err == nil {
		host = withoutPort
	}
	return strings.ToLower(strings.TrimSuffix(host, "."))
}

// refusePortal drops the connection without serving any page. A mismatched Host
// (or a missing gateway domain) must not reveal the login form at all.
func (s *server) refusePortal(w http.ResponseWriter, r *http.Request, reason string) {
	s.logger.Warn("gateway refused a connection",
		"host", requestHost(r), "remote", r.RemoteAddr, "reason", reason)

	if hijacker, ok := w.(http.Hijacker); ok {
		if conn, _, err := hijacker.Hijack(); err == nil {
			_ = conn.Close()
			return
		}
	}
	// Fallback for writers that cannot be hijacked (HTTP/2, tests).
	http.Error(w, "connection refused: "+reason, http.StatusMisdirectedRequest)
}

// handlePortalPage serves the user login page.
func (s *server) handlePortalPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		s.writeError(w, http.StatusMethodNotAllowed, "method_not_allowed", "该页面只接受 GET 请求")
		return
	}
	if icon := publicIcon(r.URL.Path); icon != "" {
		w.Header().Set("Content-Type", "image/png")
		http.ServeFileFS(w, r, s.web, icon)
		return
	}
	if portalAsset(r.URL.Path) {
		if r.URL.Path == "/sw.js" {
			w.Header().Set("Content-Type", "text/javascript; charset=utf-8")
		} else if r.URL.Path == "/manifest.webmanifest" {
			w.Header().Set("Content-Type", "application/manifest+json")
		}
		s.static.ServeHTTP(w, r)
		return
	}
	if r.URL.Path != "/" && r.URL.Path != "/login" {
		http.NotFound(w, r)
		return
	}
	s.writeEntry(w, r, "portal")
}

// handlePortalLogin authenticates ordinary portal accounts.
func (s *server) handlePortalLogin(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, maxAdminBody)

	var req portalLoginRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&req); err != nil {
		s.writeError(w, http.StatusBadRequest, "invalid_request",
			"请求体必须是 JSON，且只包含 username、password 与可选的 return_to")
		return
	}

	req.Username = strings.TrimSpace(req.Username)
	now := s.now()

	if allowed, retryAfter := s.limiter.Allow(req.Username, now); !allowed {
		seconds := int(retryAfter.Seconds() + 0.5)
		w.Header().Set("Retry-After", strconv.Itoa(seconds))
		s.writeError(w, http.StatusTooManyRequests, "too_many_attempts",
			fmt.Sprintf("登录尝试过于频繁，请 %d 秒后再试", seconds))
		return
	}

	if message := validateLoginRequest(loginRequest{Username: req.Username, Password: req.Password}); message != "" {
		s.writeError(w, http.StatusBadRequest, "invalid_request", message)
		return
	}

	user, err := s.store.GetUserByUsername(r.Context(), req.Username)
	if err != nil {
		if errors.Is(err, store.ErrUserNotFound) {
			s.store.VerifyDummy(req.Password)
			s.limiter.Fail(req.Username, now)
			s.logger.Warn("portal login failed", "username", req.Username,
				"reason", "unknown_username", "remote", r.RemoteAddr)
			s.writeError(w, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
			return
		}
		s.internalError(w, "portal login lookup", err)
		return
	}

	if err := s.store.VerifyPassword(user, req.Password); err != nil {
		s.limiter.Fail(req.Username, now)
		s.logger.Warn("portal login failed", "username", req.Username,
			"reason", "wrong_password", "remote", r.RemoteAddr)
		s.writeError(w, http.StatusUnauthorized, "invalid_credentials", "用户名或密码错误")
		return
	}

	s.limiter.Reset(req.Username)

	// The portal is for the people the pedestal serves. Administrators belong to
	// the management area, which is a different listener and a different session.
	if user.IsAdmin() {
		s.logger.Warn("portal login rejected", "username", user.Username, "reason", "admin_account",
			"remote", r.RemoteAddr)
		s.writeError(w, http.StatusForbidden, "user_only", "管理员账号请在管理端登录，此页面只接受普通账号")
		return
	}

	issued, err := s.sessions.Issue(ScopeGateway, user.Username, user.Role, now)
	if err != nil {
		s.internalError(w, "create portal session", err)
		return
	}

	domain := gatewayDomainFrom(r)
	s.setGatewayCookie(w, r, domain, issued.Access, issued.AccessExpiry)

	// The bounce target may arrive in the JSON body, in the query string (the
	// link the browser followed) or in the cookie the gateway set when it
	// redirected. The first acceptable one wins.
	redirectTo := ""
	rejected := ""
	for _, candidate := range []string{req.ReturnTo, r.URL.Query().Get("return_to"), s.returnToCookie(r)} {
		if candidate == "" {
			continue
		}
		if validated := validateReturnTo(candidate, domain); validated != "" {
			redirectTo = validated
			break
		}
		if rejected == "" {
			rejected = candidate
		}
	}
	s.clearReturnToCookie(w, r, domain)
	if redirectTo == "" && rejected != "" {
		s.logger.Warn("portal login ignored an invalid return_to",
			"return_to", rejected, "domain", domain, "remote", r.RemoteAddr)
	}
	s.logger.Info("portal login succeeded", "username", user.Username, "role", user.Role,
		"remote", r.RemoteAddr)

	var addresses []string
	var services []portalService
	var prefs *portalPreferences
	if redirectTo == "" {
		addresses, services = s.accountServices(r, *user, domain)
		prefs = s.preferences(r, user.ID, services)
	}

	s.logger.Info("portal login redirect", "user", user.Username, "return_to", redirectTo)
	s.writeJSON(w, http.StatusOK, portalSessionResponse{
		Preferences:      prefs,
		OK:               true,
		User:             &userPayload{Username: user.Username, Role: user.Role},
		ExpiresAt:        issued.AccessExpiry.UTC().Format(time.RFC3339),
		Domain:           domain,
		RedirectTo:       redirectTo,
		ReturnToRejected: redirectTo == "" && rejected != "",
		Services:         services,
		Addresses:        addresses,
		Token:            issued.Access,
		RefreshToken:     issued.Refresh,
		RefreshExpiresAt: issued.RefreshExpiry.UTC().Format(time.RFC3339),
	})
}

// Preserve legacy addresses. Only advertise concrete routes, with personal
// gates taking precedence over a shared gate at the same public address.
func (s *server) accountServices(r *http.Request, user store.User, domain string) ([]string, []portalService) {
	gates, err := s.store.ListGates(r.Context())
	if err != nil {
		s.logger.Error("list portal services", "err", err)
		return nil, nil
	}
	var addresses []string
	var services []portalService
	seen := make(map[string]int)
	for _, gate := range gates {
		if gate.UserID != nil && *gate.UserID != user.ID {
			continue
		}
		addresses = append(addresses, gate.Target(domain))
		if domain == "" || gate.ToPrefix == "*" {
			continue
		}
		gate.ToSuffix = strings.TrimPrefix(gate.RoutePrefix(), "/")
		item := portalService{ID: gate.ID, Name: gate.Name, URL: gate.Target(domain), Personal: gate.UserID != nil}
		if gate.ToPrefix == "" {
			// A directory URL keeps relative scripts and links inside the mount.
			item.URL += "/"
		}
		if i, exists := seen[item.URL]; exists {
			if item.Personal {
				services[i] = item
			}
			continue
		}
		seen[item.URL] = len(services)
		services = append(services, item)
	}
	return addresses, services
}

// handleTokenRefresh exchanges a refresh token for a new pair. The presented
// refresh token is consumed, so each one works exactly once.
func (s *server) handleTokenRefresh(w http.ResponseWriter, r *http.Request) {
	var body struct {
		RefreshToken string `json:"refresh_token"`
	}
	if !s.decodeAdminJSON(w, r, &body) {
		return
	}

	issued, err := s.sessions.Refresh(ScopeGateway, body.RefreshToken, s.now())
	if err != nil {
		s.logger.Warn("portal refresh rejected", "remote", r.RemoteAddr)
		s.writeError(w, http.StatusUnauthorized, "invalid_refresh_token", "刷新令牌无效或已过期，请重新登录")
		return
	}
	s.writeJSON(w, http.StatusOK, tokenPairResponse{
		OK:               true,
		Token:            issued.Access,
		ExpiresAt:        issued.AccessExpiry.UTC().Format(time.RFC3339),
		RefreshToken:     issued.Refresh,
		RefreshExpiresAt: issued.RefreshExpiry.UTC().Format(time.RFC3339),
	})
}

// handlePortalLogout drops the gateway session cookie.
func (s *server) handlePortalLogout(w http.ResponseWriter, r *http.Request) {
	domain := gatewayDomainFrom(r)

	for _, name := range []string{gatewayCookieSecureName, gatewayCookiePlainName} {
		if cookie, err := r.Cookie(name); err == nil {
			s.sessions.Delete(ScopeGateway, cookie.Value)
		}
	}
	if token := bearerToken(r); token != "" {
		s.sessions.Delete(ScopeGateway, token)
	}

	s.clearGatewayCookie(w, r, domain)
	s.clearReturnToCookie(w, r, domain)
	s.writeJSON(w, http.StatusOK, adminOKResponse{OK: true})
}

// handlePortalSession reports the session the portal visitors hold.
func (s *server) handlePortalSession(w http.ResponseWriter, r *http.Request) {
	domain := gatewayDomainFrom(r)

	session, ok := s.gatewaySession(r)
	if !ok {
		s.writeError(w, http.StatusUnauthorized, "unauthenticated", "尚未登录或会话已过期")
		return
	}

	var addresses []string
	var services []portalService
	var prefs *portalPreferences
	if user, err := s.store.GetUserByUsername(r.Context(), session.Username); err == nil {
		addresses, services = s.accountServices(r, *user, domain)
		prefs = s.preferences(r, user.ID, services)
	}

	s.writeJSON(w, http.StatusOK, portalSessionResponse{
		Preferences: prefs,
		OK:          true,
		User:        &userPayload{Username: session.Username, Role: session.Role},
		ExpiresAt:   session.ExpiresAt.UTC().Format(time.RFC3339),
		Domain:      domain,
		Services:    services,
		Addresses:   addresses,
	})
}
