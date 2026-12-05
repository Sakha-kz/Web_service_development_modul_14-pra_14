package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func apiRequest(h http.Handler, method, path, token, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}
func expect(t *testing.T, w *httptest.ResponseRecorder, status int) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("HTTP %d, want %d: %s", w.Code, status, w.Body.String())
	}
}
func loginAs(t *testing.T, h http.Handler, username, password string) string {
	t.Helper()
	body, err := json.Marshal(credentials{Username: username, Password: password})
	if err != nil {
		t.Fatal(err)
	}
	response := apiRequest(h, "POST", "/auth/login", "", string(body))
	expect(t, response, 200)
	var result struct {
		Token string `json:"access_token"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &result); err != nil {
		t.Fatal(err)
	}
	if result.Token == "" {
		t.Fatal("empty access token")
	}
	return result.Token
}

func TestNotesAccess(t *testing.T) {
	t.Setenv("DEMO_USER_PASSWORD", "test-user-password")
	t.Setenv("DEMO_ADMIN_PASSWORD", "test-admin-password")
	s, cleanup, err := openStore()
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	user, err := s.findUser(context.Background(), "student")
	if err != nil {
		t.Fatal(err)
	}
	admin, err := s.findUser(context.Background(), "admin")
	if err != nil {
		t.Fatal(err)
	}
	a := app{store: s, secret: []byte("test-only-secret-32-bytes-minimum"), dummyHash: user.PasswordHash}
	h := a.routes()
	expect(t, apiRequest(h, "GET", "/notes", "", ""), 401)
	expect(t, apiRequest(h, "POST", "/auth/login", "", "{\"username\":\"student\",\"password\":\"incorrect-password\"}"), 401)
	studentToken := loginAs(t, h, "student", "test-user-password")
	adminToken := loginAs(t, h, "admin", "test-admin-password")
	expect(t, apiRequest(h, "POST", "/notes", studentToken, "{\"title\":\"Student\",\"content\":\"Student note\",\"owner_id\":2}"), 400)
	expect(t, apiRequest(h, "POST", "/notes", studentToken, "{\"title\":\"Student\",\"content\":\"Student note\"}"), 201)
	expect(t, apiRequest(h, "POST", "/notes", adminToken, "{\"title\":\"Admin\",\"content\":\"Admin note\"}"), 201)
	only := apiRequest(h, "GET", "/notes", studentToken, "")
	expect(t, only, 200)
	var notes []Note
	if err := json.Unmarshal(only.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 1 || notes[0].OwnerID != user.ID {
		t.Fatal(notes)
	}
	all := apiRequest(h, "GET", "/notes", adminToken, "")
	expect(t, all, 200)
	if err := json.Unmarshal(all.Body.Bytes(), &notes); err != nil {
		t.Fatal(err)
	}
	if len(notes) != 2 || notes[1].OwnerID != admin.ID {
		t.Fatal(notes)
	}
	expect(t, apiRequest(h, "DELETE", "/notes/1", studentToken, ""), 403)
	expect(t, apiRequest(h, "DELETE", "/notes/1", adminToken, ""), 204)
	expect(t, apiRequest(h, "DELETE", "/notes/1", adminToken, ""), 404)
}
