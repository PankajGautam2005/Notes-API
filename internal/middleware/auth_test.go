package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"notes-api/internal/model"
	"notes-api/internal/platform/token"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func TestAuthRequiredAndRole(t *testing.T) {
	gin.SetMode(gin.TestMode)

	const secret = "test-secret"

	valid := func(role string) string {
		signed, err := token.Generate(1, role, secret)
		if err != nil {
			t.Fatal(err)
		}
		return "Bearer " + signed
	}

	// Correct secret, but a signing method we do not accept.
	wrongMethod, err := jwt.NewWithClaims(jwt.SigningMethodHS384, jwt.MapClaims{
		"sub": "1", "role": model.RoleAdmin, "iss": "notes-api",
		"exp": time.Now().Add(time.Minute).Unix(),
	}).SignedString([]byte(secret))
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		header string
		want   int
	}{
		{name: "admin", header: valid(model.RoleAdmin), want: http.StatusOK},
		{name: "not an admin", header: valid(model.RoleUser), want: http.StatusForbidden},
		{name: "no header", want: http.StatusUnauthorized},
		{name: "not a token", header: "Bearer junk", want: http.StatusUnauthorized},
		{name: "wrong signing method", header: "Bearer " + wrongMethod, want: http.StatusUnauthorized},
	}

	router := gin.New()
	router.Use(ErrorMiddleware(), AuthRequired(secret), RequireRole(model.RoleAdmin))
	router.GET("/test", func(c *gin.Context) { c.Status(http.StatusOK) })

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodGet, "/test", nil)
			req.Header.Set("Authorization", tt.header)

			rec := httptest.NewRecorder()
			router.ServeHTTP(rec, req)

			if rec.Code != tt.want {
				t.Errorf("status = %d, want %d: %s", rec.Code, tt.want, rec.Body)
			}
		})
	}
}
