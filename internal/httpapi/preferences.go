package httpapi

import (
	"encoding/json"
	"io"
	"net/http"
	"regexp"
	"strings"
	"unicode/utf8"

	"github.com/lyy1119/AuthDock/internal/store"
)

type portalPreferences struct {
	Color       string           `json:"color"`
	Categories  []string         `json:"categories"`
	Assignments map[int64]string `json:"assignments"`
}

var hexColor = regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)

func (p portalPreferences) valid(visible map[int64]bool) bool {
	if !hexColor.MatchString(p.Color) || p.Categories == nil || p.Assignments == nil || len(p.Categories) > 64 {
		return false
	}
	names := map[string]bool{}
	for _, name := range p.Categories {
		if name == "" || name == "未分类" || strings.TrimSpace(name) != name || utf8.RuneCountInString(name) > 32 || names[name] {
			return false
		}
		names[name] = true
	}
	for id, name := range p.Assignments {
		if !visible[id] || !names[name] {
			return false
		}
	}
	return true
}

func visibleIDs(services []portalService) map[int64]bool {
	ids := make(map[int64]bool, len(services))
	for _, service := range services {
		ids[service.ID] = true
	}
	return ids
}

func (s *server) preferences(r *http.Request, userID int64, services []portalService) *portalPreferences {
	raw, err := s.store.Setting(r.Context(), store.PortalPreferencesKey(userID))
	if err != nil {
		s.logger.Error("read portal preferences", "err", err)
		return nil
	}
	if raw == "" {
		return nil
	}
	var p portalPreferences
	if json.Unmarshal([]byte(raw), &p) != nil || p.Categories == nil || p.Assignments == nil {
		return nil
	}
	// Gate IDs are never reused. Hide obsolete or inaccessible assignments.
	ids := visibleIDs(services)
	for id := range p.Assignments {
		if !ids[id] {
			delete(p.Assignments, id)
		}
	}
	return &p
}

func (s *server) handlePreferences(w http.ResponseWriter, r *http.Request) {
	session, ok := s.gatewaySession(r)
	if !ok {
		s.writeError(w, 401, "unauthenticated", "请重新登录")
		return
	}
	user, err := s.store.GetUserByUsername(r.Context(), session.Username)
	if err != nil || user.IsAdmin() {
		s.writeError(w, 403, "user_only", "仅限普通账号")
		return
	}
	var body struct {
		Username    string            `json:"username"`
		Preferences portalPreferences `json:"preferences"`
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 256<<10))
	decoder.DisallowUnknownFields()
	if decoder.Decode(&body) != nil || decoder.Decode(new(any)) != io.EOF || body.Username != session.Username {
		s.writeError(w, 400, "invalid_request", "请刷新页面后重试")
		return
	}
	_, services := s.accountServices(r, *user, gatewayDomainFrom(r))
	if !body.Preferences.valid(visibleIDs(services)) {
		s.writeError(w, 400, "invalid_preferences", "请检查主题色、分类名称和服务权限")
		return
	}
	data, err := json.Marshal(body.Preferences)
	if err == nil {
		err = s.store.SetSetting(r.Context(), store.PortalPreferencesKey(user.ID), string(data))
	}
	if err != nil {
		s.internalError(w, "save portal preferences", err)
		return
	}
	s.writeJSON(w, 200, adminOKResponse{OK: true})
}
