package cookie

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"backend/internal/config"

	"github.com/gin-gonic/gin"
)

func cookieCfg() config.CookieConfig {
	return config.CookieConfig{
		RefreshName: "refresh_token",
		Secure:      false,
		SameSite:    "Lax",
		Path:        config.DefaultRefreshCookiePath,
	}
}

func setCookieHeaders(t *testing.T, rec *httptest.ResponseRecorder) []string {
	t.Helper()
	return rec.Header().Values("Set-Cookie")
}

func TestSetRefreshTokenExpiresLegacyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	SetRefreshToken(c, cookieCfg(), "tok", time.Now().Add(time.Hour))
	headers := setCookieHeaders(t, rec)
	if len(headers) < 2 {
		t.Fatalf("expected current and legacy Set-Cookie, got %v", headers)
	}

	var sawCurrent, sawLegacy bool
	for _, h := range headers {
		if strings.Contains(h, "refresh_token=tok") && strings.Contains(h, "Path=/api") && !strings.Contains(h, "Path=/api/auth/refresh") {
			sawCurrent = true
		}
		if strings.Contains(h, "refresh_token=;") && strings.Contains(h, "Path=/api/auth/refresh") && strings.Contains(h, "Max-Age=0") {
			sawLegacy = true
		}
	}
	if !sawCurrent || !sawLegacy {
		t.Fatalf("current=%v legacy=%v headers=%v", sawCurrent, sawLegacy, headers)
	}
}

func TestClearRefreshTokenExpiresLegacyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	ClearRefreshToken(c, cookieCfg())
	headers := setCookieHeaders(t, rec)

	var sawCurrent, sawLegacy bool
	for _, h := range headers {
		if strings.Contains(h, "refresh_token=;") && strings.Contains(h, "Max-Age=0") && strings.Contains(h, "Path=/api") && !strings.Contains(h, "Path=/api/auth/refresh") {
			sawCurrent = true
		}
		if strings.Contains(h, "refresh_token=;") && strings.Contains(h, "Max-Age=0") && strings.Contains(h, "Path=/api/auth/refresh") {
			sawLegacy = true
		}
	}
	if !sawCurrent || !sawLegacy {
		t.Fatalf("current=%v legacy=%v headers=%v", sawCurrent, sawLegacy, headers)
	}
}

func TestSetRefreshTokenSkipsLegacyWhenAlreadyOnLegacyPath(t *testing.T) {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	c.Request = httptest.NewRequest(http.MethodGet, "/", nil)

	cfg := cookieCfg()
	cfg.Path = config.LegacyRefreshCookiePath
	SetRefreshToken(c, cfg, "tok", time.Now().Add(time.Hour))
	headers := setCookieHeaders(t, rec)
	if len(headers) != 1 {
		t.Fatalf("expected a single Set-Cookie, got %v", headers)
	}
	if !strings.Contains(headers[0], "Path=/api/auth/refresh") {
		t.Fatalf("header: %s", headers[0])
	}
}
