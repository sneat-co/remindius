// Package smoke holds a runtime end-to-end smoke test against the *deployed*
// Remindius API (api.sneat.cloud). It proves the live path — auth → facade →
// dalgo write → state machine — beyond a compile/deploy check.
//
// It is env-gated and skips cleanly (so `go test ./...` and CI stay green)
// unless the three test-account variables are set:
//
//	REMINDIUS_TEST_EMAIL      a Firebase test user's email
//	REMINDIUS_TEST_PASSWORD   that user's password
//	REMINDIUS_TEST_SPACE_ID   a space the user is a member of
//
// Optional overrides: REMINDIUS_API_BASE (default https://api.sneat.cloud/v0),
// FIREBASE_WEB_API_KEY (default: the public remindius-app web key).
//
//	Run: REMINDIUS_TEST_EMAIL=… REMINDIUS_TEST_PASSWORD=… REMINDIUS_TEST_SPACE_ID=… \
//		go test ./smoke/ -run TestRemindiusLiveSmoke -v
package smoke

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"testing"
	"time"
)

const (
	defaultAPIBase   = "https://api.sneat.cloud/v0"
	defaultWebAPIKey = "AIzaSyCeQu1WC182yD0VHrRm4nHUxVf27fY-MLQ" // public client web key
)

func TestRemindiusLiveSmoke(t *testing.T) {
	email := os.Getenv("REMINDIUS_TEST_EMAIL")
	password := os.Getenv("REMINDIUS_TEST_PASSWORD")
	spaceID := os.Getenv("REMINDIUS_TEST_SPACE_ID")
	if email == "" || password == "" || spaceID == "" {
		t.Skip("set REMINDIUS_TEST_EMAIL, REMINDIUS_TEST_PASSWORD and REMINDIUS_TEST_SPACE_ID to run the live smoke test")
	}
	apiBase := getenv("REMINDIUS_API_BASE", defaultAPIBase)
	apiKey := getenv("FIREBASE_WEB_API_KEY", defaultWebAPIKey)

	token := signIn(t, apiKey, email, password)

	// 1. Create a reminder.
	var created struct {
		ID string `json:"id"`
	}
	status := postJSON(t, apiBase+"/remindius/create_reminder", token, map[string]any{
		"spaceID":    spaceID,
		"title":      "smoke " + time.Now().UTC().Format(time.RFC3339),
		"assignedTo": "smoke",
		"due":        map[string]any{"text": "soon"},
	}, &created)
	if status != http.StatusCreated || created.ID == "" {
		t.Fatalf("create_reminder: status=%d id=%q (want 201 + id)", status, created.ID)
	}
	t.Logf("created reminder %s", created.ID)

	// 2. Mark it done.
	status = postJSON(t, apiBase+"/remindius/mark_done", token, map[string]any{
		"spaceID": spaceID, "reminderID": created.ID,
	}, nil)
	if status != http.StatusNoContent && status != http.StatusOK {
		t.Fatalf("mark_done: status=%d (want 204/200)", status)
	}

	// 3. An illegal transition on the now-completed reminder must be rejected.
	status = postJSON(t, apiBase+"/remindius/mark_done", token, map[string]any{
		"spaceID": spaceID, "reminderID": created.ID,
	}, nil)
	if status >= 200 && status < 300 {
		t.Fatalf("second mark_done should be rejected, got status=%d", status)
	}
	t.Logf("illegal transition correctly rejected with status=%d", status)
}

// signIn exchanges email/password for a Firebase ID token via the Identity
// Toolkit REST API (the same flow the web client uses).
func signIn(t *testing.T, apiKey, email, password string) string {
	t.Helper()
	body, _ := json.Marshal(map[string]any{
		"email": email, "password": password, "returnSecureToken": true,
	})
	url := "https://identitytoolkit.googleapis.com/v1/accounts:signInWithPassword?key=" + apiKey
	resp, err := http.Post(url, "application/json", bytes.NewReader(body))
	if err != nil {
		t.Fatalf("signIn request failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(resp.Body)
		t.Fatalf("signIn status %d: %s", resp.StatusCode, b)
	}
	var out struct {
		IDToken string `json:"idToken"`
	}
	if err = json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("signIn decode failed: %v", err)
	}
	if out.IDToken == "" {
		t.Fatal("signIn returned an empty idToken")
	}
	return out.IDToken
}

// postJSON POSTs body as JSON with a bearer token, optionally decodes the
// response into out, and returns the HTTP status code.
func postJSON(t *testing.T, url, token string, body any, out any) int {
	t.Helper()
	buf, _ := json.Marshal(body)
	req, err := http.NewRequest(http.MethodPost, url, bytes.NewReader(buf))
	if err != nil {
		t.Fatalf("build request %s: %v", url, err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatalf("POST %s failed: %v", url, err)
	}
	defer func() { _ = resp.Body.Close() }()
	if out != nil && resp.StatusCode >= 200 && resp.StatusCode < 300 {
		_ = json.NewDecoder(resp.Body).Decode(out)
	}
	return resp.StatusCode
}

func getenv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}
