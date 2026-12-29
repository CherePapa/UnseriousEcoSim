package api

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/CherePapa/EcoSim/internal/core"
	"github.com/gin-gonic/gin"
)

func newTestServer(t *testing.T) *Server {
	t.Helper()
	gin.SetMode(gin.TestMode)
	game, err := core.NewGame(t.TempDir())
	if err != nil {
		t.Fatalf("NewGame: %v", err)
	}
	return NewServer(game, "")
}

func doRequest(t *testing.T, srv *Server, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatal(err)
		}
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	return rec
}

func TestTickAndGetGame(t *testing.T) {
	srv := newTestServer(t)

	rec := doRequest(t, srv, http.MethodPost, "/tick", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("tick status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, srv, http.MethodGet, "/game", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("game status = %d", rec.Code)
	}
	var state struct {
		Time      int            `json:"time"`
		Era       string         `json:"era"`
		Countries map[string]any `json:"countries"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if state.Time != 1 {
		t.Errorf("time = %d, want 1", state.Time)
	}
	if state.Era != "stone" {
		t.Errorf("era = %q, want stone", state.Era)
	}
	if len(state.Countries) != 22 {
		t.Errorf("countries = %d, want 22 random countries", len(state.Countries))
	}
}

func TestSaveListLoad(t *testing.T) {
	srv := newTestServer(t)

	doRequest(t, srv, http.MethodPost, "/tick", nil)
	doRequest(t, srv, http.MethodPost, "/tick", nil)

	rec := doRequest(t, srv, http.MethodPost, "/save", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("save status = %d, body = %s", rec.Code, rec.Body.String())
	}
	var saved struct {
		File string `json:"file"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if saved.File == "" {
		t.Fatal("save returned empty file name")
	}

	rec = doRequest(t, srv, http.MethodGet, "/saves", nil)
	var list struct {
		Saves []string `json:"saves"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list.Saves) != 1 || list.Saves[0] != saved.File {
		t.Fatalf("saves = %v, want [%s]", list.Saves, saved.File)
	}

	// Тикаем дальше, затем загружаем сохранение — время должно откатиться к 2.
	doRequest(t, srv, http.MethodPost, "/tick", nil)
	rec = doRequest(t, srv, http.MethodPost, "/load", map[string]string{"file": saved.File})
	if rec.Code != http.StatusOK {
		t.Fatalf("load status = %d, body = %s", rec.Code, rec.Body.String())
	}

	rec = doRequest(t, srv, http.MethodGet, "/game", nil)
	var state struct {
		Time int `json:"time"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &state); err != nil {
		t.Fatal(err)
	}
	if state.Time != 2 {
		t.Errorf("time after load = %d, want 2", state.Time)
	}
}

func TestLoadRejectsBadRequests(t *testing.T) {
	srv := newTestServer(t)

	if rec := doRequest(t, srv, http.MethodPost, "/load", map[string]string{}); rec.Code != http.StatusBadRequest {
		t.Errorf("missing file: status = %d, want 400", rec.Code)
	}
	if rec := doRequest(t, srv, http.MethodPost, "/load", map[string]string{"file": "../evil.json"}); rec.Code != http.StatusBadRequest {
		t.Errorf("traversal: status = %d, want 400", rec.Code)
	}
}
