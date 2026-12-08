package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestRateLimiterWindow(t *testing.T) {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)

	limiter := newRateLimiter(2, time.Minute)
	limiter.now = func() time.Time { return clock }

	steps := []struct {
		name    string
		advance time.Duration
		ip      string
		want    bool
	}{
		{name: "first", ip: "a", want: true},
		{name: "second", advance: 30 * time.Second, ip: "a", want: true},
		{name: "over the limit", ip: "a", want: false},
		{name: "another IP is separate", ip: "b", want: true},
		{name: "first one has expired", advance: 30 * time.Second, ip: "a", want: true},
		{name: "full again", ip: "a", want: false},
		{name: "after a quiet spell", advance: 2 * time.Minute, ip: "a", want: true},
	}

	for _, step := range steps {
		clock = clock.Add(step.advance)

		if got, _ := limiter.allow(step.ip); got != step.want {
			t.Fatalf("%s: allowed = %v, want %v", step.name, got, step.want)
		}
	}

	if _, remembered := limiter.hits["b"]; remembered {
		t.Error("idle client was not forgotten")
	}
}

func TestRateLimitIgnoresForwardedFor(t *testing.T) {
	gin.SetMode(gin.TestMode)

	router := gin.New()
	if err := router.SetTrustedProxies(nil); err != nil {
		t.Fatal(err)
	}
	router.Use(ErrorMiddleware(), RateLimit(1, time.Minute))
	router.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	var rec *httptest.ResponseRecorder
	for _, fakeIP := range []string{"1.1.1.1", "2.2.2.2"} {
		req := httptest.NewRequest(http.MethodGet, "/test", nil)
		req.Header.Set("X-Forwarded-For", fakeIP)

		rec = httptest.NewRecorder()
		router.ServeHTTP(rec, req)
	}

	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "60" {
		t.Errorf("status = %d, Retry-After = %q", rec.Code, rec.Header().Get("Retry-After"))
	}
}

func TestSecurityHeadersAndCORS(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const allowed = "http://localhost:3000"

	tests := []struct {
		name       string
		origins    []string
		method     string
		origin     string
		wantCode   int
		wantHeader string // Access-Control-Allow-Origin
	}{
		{name: "allowed origin", origins: []string{allowed}, method: "GET", origin: allowed, wantCode: 200, wantHeader: allowed},
		{name: "preflight", origins: []string{allowed}, method: "OPTIONS", origin: allowed, wantCode: 204, wantHeader: allowed},
		{name: "other origin", origins: []string{allowed}, method: "GET", origin: "http://evil.test", wantCode: 403},
		{name: "CORS not configured", method: "GET", origin: allowed, wantCode: 200},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			router := gin.New()
			router.Use(SecurityHeaders(), CORS(tt.origins))
			router.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

			req := httptest.NewRequest(tt.method, "/test", nil)
			req.Header.Set("Origin", tt.origin)
			req.Header.Set("Access-Control-Request-Method", "GET")

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.wantCode {
				t.Errorf("status = %d, want %d", rec.Code, tt.wantCode)
			}

			if got := rec.Header().Get("Access-Control-Allow-Origin"); got != tt.wantHeader {
				t.Errorf("allow origin = %q, want %q", got, tt.wantHeader)
			}

			if rec.Header().Get("X-Content-Type-Options") != "nosniff" {
				t.Error("security headers missing")
			}
		})
	}
}
