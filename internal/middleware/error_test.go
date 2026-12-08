package middleware

import (
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"notes-api/internal/platform/apperror"
	"notes-api/internal/service"

	"github.com/gin-gonic/gin"
)

func get(t *testing.T, handlers ...gin.HandlerFunc) *httptest.ResponseRecorder {
	t.Helper()
	gin.SetMode(gin.TestMode)

	router := gin.New()
	router.GET("/test", handlers...)

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/test", nil))

	return rec
}

func TestErrorMiddleware(t *testing.T) {
	tests := []struct {
		name     string
		err      error
		want     int
		wantBody string
	}{
		{
			name:     "app error",
			err:      apperror.BadRequest("INVALID_ID", "Invalid note ID"),
			want:     http.StatusBadRequest,
			wantBody: `{"success":false,"message":"Invalid note ID","error":"INVALID_ID"}`,
		},
		{
			name:     "note not found",
			err:      service.ErrNoteNotFound,
			want:     http.StatusNotFound,
			wantBody: `{"success":false,"message":"Note not found","error":"NOTE_NOT_FOUND"}`,
		},
		{
			name:     "generic not found",
			err:      apperror.ErrNotFound,
			want:     http.StatusNotFound,
			wantBody: `{"success":false,"message":"Resource not found","error":"NOT_FOUND"}`,
		},
		{
			name:     "duplicate email",
			err:      service.ErrEmailExists,
			want:     http.StatusConflict,
			wantBody: `{"success":false,"message":"Email already registered","error":"EMAIL_EXISTS"}`,
		},
		{
			name:     "unknown error is hidden",
			err:      errors.New("password for db is hunter2"),
			want:     http.StatusInternalServerError,
			wantBody: `{"success":false,"message":"Internal server error","error":"INTERNAL_ERROR"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := get(t, ErrorMiddleware(), func(c *gin.Context) { c.Error(tt.err) })

			if rec.Code != tt.want || rec.Body.String() != tt.wantBody {
				t.Errorf("got %d %s, want %d %s", rec.Code, rec.Body, tt.want, tt.wantBody)
			}
		})
	}
}

// The /panic route exists only inside this test, so it can never be called on
// the real server.
func TestRecovery(t *testing.T) {
	// Keep the expected stack trace out of the test output.
	original := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = io.Discard
	t.Cleanup(func() { gin.DefaultErrorWriter = original })

	rec := get(t, Recovery(), func(*gin.Context) { panic("boom") })

	want := `{"success":false,"message":"Internal server error","error":"INTERNAL_ERROR"}`
	if rec.Code != http.StatusInternalServerError || rec.Body.String() != want {
		t.Errorf("got %d %s, want 500 %s", rec.Code, rec.Body, want)
	}
}
