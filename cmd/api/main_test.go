package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"notes-api/internal/database"
	"notes-api/internal/testdb"

	"github.com/gin-gonic/gin"
)

// One user's journey through the real router and a real database.
func TestAPIEndToEnd(t *testing.T) {
	db, cfg := testdb.New(t)
	if err := database.Migrate(db); err != nil {
		t.Fatal(err)
	}

	gin.SetMode(gin.TestMode)
	router, err := newRouter(cfg, db)
	if err != nil {
		t.Fatal(err)
	}

	var accessToken string

	call := func(method, path, body string, want int) map[string]any {
		t.Helper()

		req := httptest.NewRequest(method, "/api/v1"+path, strings.NewReader(body))
		if accessToken != "" {
			req.Header.Set("Authorization", "Bearer "+accessToken)
		}

		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)

		if rec.Code != want {
			t.Fatalf("%s %s = %d, want %d: %s", method, path, rec.Code, want, rec.Body)
		}

		var out struct {
			Data map[string]any `json:"data"`
		}
		// List and empty responses have no data object; that is fine here.
		_ = json.Unmarshal(rec.Body.Bytes(), &out)

		return out.Data
	}

	call("GET", "/notes", "", http.StatusUnauthorized)

	registered := call("POST", "/auth/register",
		`{"name":"A","email":"a@x.test","password":"password123"}`, http.StatusCreated)
	accessToken = registered["token"].(string)
	refresh := `{"refresh_token":"` + registered["refresh_token"].(string) + `"}`

	call("GET", "/auth/me", "", http.StatusOK)
	call("POST", "/notes", `{"title":"First"}`, http.StatusCreated)
	call("GET", "/notes?title=fir&sort=title", "", http.StatusOK)
	call("PUT", "/notes/1", `{"title":"Renamed"}`, http.StatusOK)
	call("GET", "/admin/users", "", http.StatusForbidden)
	call("DELETE", "/notes/1", "", http.StatusNoContent)
	call("GET", "/notes/1", "", http.StatusNotFound)

	call("POST", "/auth/refresh", refresh, http.StatusOK)
	call("POST", "/auth/refresh", refresh, http.StatusUnauthorized) // already used
	call("GET", "/no-such-route", "", http.StatusNotFound)

	// Five login attempts are allowed per minute.
	for range 5 {
		call("POST", "/auth/login", `{}`, http.StatusBadRequest)
	}
	call("POST", "/auth/login", `{}`, http.StatusTooManyRequests)
}
