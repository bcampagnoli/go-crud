package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/bcampagnoli/go-crud/internal/store"
)

const (
	validBio  = "Backend developer who likes Go."
	unknownID = "a656eaa6-0ba5-4870-82a9-bf8e4d914811"
)

func request(t *testing.T, h http.Handler, method, path, body string, wantStatus int) string {
	t.Helper()
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(method, path, strings.NewReader(body)))

	if rec.Code != wantStatus {
		t.Fatalf("%s %s: got status %d, want %d: %s", method, path, rec.Code, wantStatus, rec.Body)
	}
	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf("%s %s: got Content-Type %q", method, path, got)
	}
	return rec.Body.String()
}

func userBody(first, last, bio string) string {
	b, _ := json.Marshal(map[string]string{"first_name": first, "last_name": last, "bio": bio})
	return string(b)
}

func decodeUser(t *testing.T, body string) store.User {
	t.Helper()
	var resp struct{ User store.User }
	if err := json.Unmarshal([]byte(body), &resp); err != nil {
		t.Fatal(err)
	}
	return resp.User
}

func TestUserLifecycle(t *testing.T) {
	h := newRouter(store.NewUserRepo())

	request(t, h, "GET", "/", "", 200)
	if got := request(t, h, "GET", "/api/users", "", 200); got != `{"users":[]}` {
		t.Errorf("empty list: got %s", got)
	}

	created := decodeUser(t, request(t, h, "POST", "/api/users", userBody(" Ana ", "Silva", validBio), 201))
	if created.Id == "" || created.FirstName != "Ana" || created.Bio != validBio {
		t.Fatalf("created: got %+v", created)
	}
	path := "/api/users/" + created.Id

	if got := decodeUser(t, request(t, h, "GET", path, "", 200)); got != created {
		t.Errorf("found: got %+v, want %+v", got, created)
	}
	request(t, h, "GET", "/api/users/"+strings.ToUpper(created.Id), "", 200)

	// Blank fields must not overwrite the stored ones.
	want := created
	want.LastName = "Souza"
	if got := decodeUser(t, request(t, h, "PUT", path, `{"first_name":"   ","last_name":"Souza"}`, 200)); got != want {
		t.Errorf("updated: got %+v, want %+v", got, want)
	}

	request(t, h, "DELETE", path, "", 200)
	request(t, h, "GET", path, "", 404)
}

func TestInvalidRequests(t *testing.T) {
	h := newRouter(store.NewUserRepo())
	user := decodeUser(t, request(t, h, "POST", "/api/users", userBody("Ana", "Silva", validBio), 201))
	path := "/api/users/" + user.Id

	tests := []struct {
		name, method, path, body string
		status                   int
		contains                 string
	}{
		{"malformed JSON", "POST", "/api/users", `{`, 422, "error"},
		{"body too large", "POST", "/api/users", userBody("Ana", "Silva", strings.Repeat("a", maxBodyBytes)), 413, "error"},
		{"blank fields", "POST", "/api/users", `{}`, 400, "cannot be blank"},
		{"short name", "POST", "/api/users", userBody("A", "Silva", validBio), 400, "first_name"},
		{"long last name", "POST", "/api/users", userBody("Ana", strings.Repeat("a", 21), validBio), 400, "last_name"},
		{"long bio", "POST", "/api/users", userBody("Ana", "Silva", strings.Repeat("a", 451)), 400, "bio"},
		{"long bio on update", "PUT", path, userBody("", "", strings.Repeat("a", 451)), 400, "bio"},
		{"get with bad id", "GET", "/api/users/123", "", 400, "uuid"},
		{"update with bad id", "PUT", "/api/users/123", `{}`, 400, "uuid"},
		{"delete with bad id", "DELETE", "/api/users/123", "", 400, "uuid"},
		{"get unknown", "GET", "/api/users/" + unknownID, "", 404, "not found"},
		{"update unknown", "PUT", "/api/users/" + unknownID, `{}`, 404, "not found"},
		{"delete unknown", "DELETE", "/api/users/" + unknownID, "", 404, "not found"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := request(t, h, tt.method, tt.path, tt.body, tt.status); !strings.Contains(got, tt.contains) {
				t.Errorf("got %s, want it to contain %q", got, tt.contains)
			}
		})
	}
}
