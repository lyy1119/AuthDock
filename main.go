// Command AuthDock is a small SSO pedestal: one SQLite database, one users
// table and an admin-only login for the management area.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/lyy1119/AuthDock/internal/httpapi"
	"github.com/lyy1119/AuthDock/internal/passwd"
	"github.com/lyy1119/AuthDock/internal/store"
	"github.com/lyy1119/AuthDock/internal/webui"
)

const bannerRule = "──────────────────────────────────────────────────────────────────────"

// Build metadata. Release builds inject real values through
// -ldflags "-X main.version=... -X main.commit=... -X main.buildDate=...";
// the defaults describe a plain `go build`.
var (
	version   = "dev"
	commit    = "unknown"
	buildDate = "unknown"
)

func main() {
	if err := run(); err != nil {
		slog.Error("AuthDock stopped", "err", err)
		os.Exit(1)
	}
}

func run() error {
	addr := flag.String("addr", envOr("AUTH_DOCK_ADDR", "127.0.0.1:8080"), "HTTP listen address")
	dbPath := flag.String("db", envOr("AUTH_DOCK_DB", "data/authdock.db"), "path to the SQLite database file")
	gatewayAddr := flag.String("gateway-addr",
		firstNonEmpty(os.Getenv("AUTH_DOCK_GATEWAY_ADDR"), "127.0.0.1:8081"),
		"HTTP listen address of the gateway (login portal + published services); put Caddy in front for TLS")
	portalAddr := flag.String("portal-addr", envOr("AUTH_DOCK_PORTAL_ADDR", ""),
		"optional extra listener that only serves the login portal (empty disables it)")
	noDNCheck := flag.Bool("no-dn-check", envBool("AUTH_DOCK_NO_DN_CHECK"),
		"skip the gateway domain check on the user portal (debug only)")
	webDist := flag.String("web-dist", envOr("AUTH_DOCK_WEB_DIST", "web/dist"), "path to the compiled portal and management UI")
	showVersion := flag.Bool("version", false, "print version information and exit")
	resetAdminPassword := flag.Bool("reset-admin-password", false,
		"give the admin account a new random password (creating the account if needed), print it once and exit")
	flag.Parse()

	if *showVersion {
		fmt.Printf("AuthDock %s (commit %s, built %s)\n", version, commit, buildDate)
		return nil
	}

	var optionsWebUI fs.FS
	if !*resetAdminPassword {
		var err error
		optionsWebUI, err = webui.Open(*webDist)
		if err != nil {
			return err
		}
	}

	setSecureUmask()

	refreshTTL := httpapi.DefaultRefreshTTL
	if raw := os.Getenv("AUTH_DOCK_REFRESH_TTL"); raw != "" {
		if parsed, err := time.ParseDuration(raw); err == nil && parsed > 0 {
			refreshTTL = parsed
		} else {
			fmt.Fprintf(os.Stderr, "AUTH_DOCK_REFRESH_TTL=%q is not a duration, using %s\n", raw, refreshTTL)
		}
	}

	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelInfo}))
	slog.SetDefault(logger)

	hasher, err := passwd.NewHasher(passwd.DefaultParams())
	if err != nil {
		return fmt.Errorf("configure password hasher: %w", err)
	}

	db, err := store.Open(*dbPath, hasher)
	if err != nil {
		return err
	}
	defer db.Close()

	// Report and banner the absolute path: a relative path makes it far too easy
	// to end up with two databases (one per working directory) and two different
	// bootstrap passwords.
	dbFile := *dbPath
	if abs, err := filepath.Abs(*dbPath); err == nil {
		dbFile = abs
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if *resetAdminPassword {
		password, created, err := db.ResetAdminPassword(ctx)
		if err != nil {
			return fmt.Errorf("reset admin password: %w", err)
		}
		printResetBanner(dbFile, store.BootstrapAdminUsername, created, password)
		return nil
	}

	password, created, err := db.SeedBootstrapAdmin(ctx)
	if err != nil {
		return fmt.Errorf("seed bootstrap administrator: %w", err)
	}
	if created {
		printBootstrapCredentials(dbFile, store.BootstrapAdminUsername, password)
		// Drop the reference as soon as the banner is written; the plaintext is
		// not needed again and is never logged through slog.
		password = ""
	} else {
		users, err := db.CountUsers(ctx)
		if err != nil {
			return fmt.Errorf("count users: %w", err)
		}
		logger.Info("users table already initialized; the bootstrap password is not printed again",
			"users", users, "db", dbFile,
			"hint", "run `authdock -reset-admin-password` if that password was lost or never saved")
	}

	// Sessions live in the database, so a restart no longer signs everybody out.
	// The gateway and the management UI share storage but use separate sessions.
	options := httpapi.Options{
		Store:     db,
		Sessions:  httpapi.NewDBSessions(db, httpapi.DefaultSessionTTL, refreshTTL),
		Limiter:   httpapi.NewAttemptLimiter(5, time.Minute, 15*time.Minute),
		Logger:    logger,
		NoDNCheck: *noDNCheck,
		WebUI:     optionsWebUI,
	}

	adminSrv := &http.Server{
		Addr:              *addr,
		Handler:           httpapi.New(options),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	gatewaySrv := &http.Server{
		Addr:              *gatewayAddr,
		Handler:           httpapi.NewGateway(options),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	// An extra portal listener on the same address as the gateway would only
	// fight it for the port, so it is skipped with a warning instead.
	if *portalAddr != "" && *portalAddr == *gatewayAddr {
		logger.Warn("ignoring -portal-addr: it is the same address as -gateway-addr",
			"addr", *portalAddr)
		*portalAddr = ""
	}

	var portalSrv *http.Server
	if *portalAddr != "" {
		portalSrv = &http.Server{
			Addr:              *portalAddr,
			Handler:           httpapi.NewPortal(options),
			ReadHeaderTimeout: 5 * time.Second,
			ReadTimeout:       15 * time.Second,
			WriteTimeout:      30 * time.Second,
			IdleTimeout:       60 * time.Second,
		}
	}

	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	serveErr := make(chan error, 3)
	go func() {
		logger.Info("AuthDock listening", "version", version, "addr", *addr, "db", dbFile,
			"login_page", "http://"+*addr+"/login")
		if err := adminSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- fmt.Errorf("admin listener: %w", err)
		}
	}()
	domainCheck := "on"
	if *noDNCheck {
		domainCheck = "off (-no-dn-check)"
	}
	go func() {
		logger.Info("AuthDock gateway listening", "addr", *gatewayAddr, "domain_check", domainCheck)
		if err := gatewaySrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			serveErr <- fmt.Errorf("gateway listener: %w", err)
		}
	}()
	if portalSrv != nil {
		logger.Warn("the extra portal listener only serves the gateway domain itself: " +
			"subdomains are refused there, point your reverse proxy at -gateway-addr instead")
		go func() {
			logger.Info("AuthDock portal listening", "addr", *portalAddr, "domain_check", domainCheck)
			if err := portalSrv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
				serveErr <- fmt.Errorf("portal listener: %w", err)
			}
		}()
	}

	select {
	case err := <-serveErr:
		return fmt.Errorf("serve http: %w", err)
	case <-shutdownCtx.Done():
	}

	logger.Info("shutting down")
	stopCtx, cancelStop := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStop()
	servers := []*http.Server{adminSrv, gatewaySrv}
	if portalSrv != nil {
		servers = append(servers, portalSrv)
	}
	for _, srv := range servers {
		if err := srv.Shutdown(stopCtx); err != nil {
			return fmt.Errorf("shutdown %s: %w", srv.Addr, err)
		}
	}
	return nil
}

// printBootstrapCredentials writes the one-time administrator password to
// stdout. The plaintext only ever exists here: the database stores an Argon2id
// hash, so the password cannot be recovered later.
func printBootstrapCredentials(dbPath, username, password string) {
	fmt.Fprintf(os.Stdout, `
%s
  AuthDock 已初始化默认管理员账号（users 表原本为空）

    username : %s
    password : %s

  Only show once —— 该密码只显示这一次，请立即保存到安全的地方。
  数据库中只保存 Argon2id 哈希，关闭本提示后无法再取回该密码。
  登录时只填冒号右边这 8 个字符，不要带空格或 "password :" 前缀。
  忘记密码可随时执行：authdock -reset-admin-password
  database : %s
%s

`, bannerRule, username, password, dbPath, bannerRule)
}

// printResetBanner writes the one-time replacement password for the admin
// account after -reset-admin-password.
func printResetBanner(dbFile, username string, created bool, password string) {
	headline := "已重置管理员密码（Only show once）"
	if created {
		headline = "users 表中没有 admin 账号，已创建并生成密码（Only show once）"
	}
	fmt.Fprintf(os.Stdout, `
%s
  %s

    username : %s
    password : %s

  该密码只显示这一次，请立即保存；数据库中只保存 Argon2id 哈希。
  登录时只填冒号右边这 8 个字符，不要带空格或 "password :" 前缀。
  database : %s
%s

`, bannerRule, headline, username, password, dbFile, bannerRule)
}

// firstNonEmpty returns the first non-empty value.
func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func envOr(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}

// envBool reads a boolean switch from the environment. Anything other than a
// recognised true value is false, so a typo cannot silently enable a debug mode.
func envBool(key string) bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(key))) {
	case "1", "true", "yes", "on":
		return true
	}
	return false
}
