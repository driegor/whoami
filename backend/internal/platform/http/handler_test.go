package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/driegor/whoami/backend/internal/game"
	"github.com/driegor/whoami/backend/internal/platform/memory"
)

func setupHandler() (*Handler, *http.ServeMux) {
	store := memory.NewRoomStore()
	svc := game.NewService(store)
	h := NewHandler(svc)
	mux := http.NewServeMux()
	h.Register(mux)
	return h, mux
}

func TestHealth(t *testing.T) {
	_, mux := setupHandler()

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", rec.Code, http.StatusOK)
	}

	body := strings.TrimSpace(rec.Body.String())
	if body != `{"status":"ok"}` {
		t.Errorf("body = %q, want %q", body, `{"status":"ok"}`)
	}
}

func TestCreateRoom(t *testing.T) {
	tests := []struct {
		name       string
		body       string
		wantStatus int
	}{
		{
			name:       "valid request",
			body:       `{"host_name":"Alice","category":"demo"}`,
			wantStatus: http.StatusCreated,
		},
		{
			name:       "missing host name",
			body:       `{"category":"demo"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid category",
			body:       `{"host_name":"Alice","category":"extreme"}`,
			wantStatus: http.StatusBadRequest,
		},
		{
			name:       "invalid json",
			body:       `not json`,
			wantStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, mux := setupHandler()
			req := httptest.NewRequest(http.MethodPost, "/rooms", strings.NewReader(tt.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			if rec.Code != tt.wantStatus {
				t.Errorf("status = %d, want %d, body = %s", rec.Code, tt.wantStatus, rec.Body.String())
			}
		})
	}
}

func TestGetRoom(t *testing.T) {
	_, mux := setupHandler()

	// Create a room first
	createReq := httptest.NewRequest(http.MethodPost, "/rooms", strings.NewReader(`{"host_name":"Alice","category":"demo"}`))
	createReq.Header.Set("Content-Type", "application/json")
	createRec := httptest.NewRecorder()
	mux.ServeHTTP(createRec, createReq)

	if createRec.Code != http.StatusCreated {
		t.Fatalf("failed to create room: %s", createRec.Body.String())
	}

	// Extract code from response (find "code":"XXXXXX")
	body := createRec.Body.String()
	codeIdx := strings.Index(body, `"code":"`) + 8
	code := body[codeIdx : codeIdx+6]

	// Get the room
	getReq := httptest.NewRequest(http.MethodGet, "/rooms/"+code, nil)
	getRec := httptest.NewRecorder()
	mux.ServeHTTP(getRec, getReq)

	if getRec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d", getRec.Code, http.StatusOK)
	}

	// Not found
	notFoundReq := httptest.NewRequest(http.MethodGet, "/rooms/NOCODE", nil)
	notFoundRec := httptest.NewRecorder()
	mux.ServeHTTP(notFoundRec, notFoundReq)

	if notFoundRec.Code != http.StatusNotFound {
		t.Errorf("status = %d, want %d", notFoundRec.Code, http.StatusNotFound)
	}
}
