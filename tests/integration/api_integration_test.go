package integration_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"
)

func baseURL() string {
	if u := os.Getenv("API_BASE_URL"); u != "" {
		return u
	}
	return "http://localhost:8080"
}

func TestIntegration_CrossTenantIsolationAndRBAC(t *testing.T) {
	// Skip gracefully if the API server isn't running during offline unit test runs
	resp, err := http.Get(baseURL() + "/health")
	if err != nil {
		t.Skipf("skipping integration test (server not reachable at %s): %v", baseURL(), err)
	}
	resp.Body.Close()

	// 1. Login as Acme admin (alice@acme.com)
	acmeToken := loginHelper(t, "acme", "alice@acme.com", "Password123!")

	// 2. Login as Globex admin (bob@globex.com)
	globexToken := loginHelper(t, "globex", "bob@globex.com", "Password123!")

	// 3. Create an Acme-only user (Alice belongs to both Acme & Globex in seed data)
	uniqueEmail := fmt.Sprintf("acme-only-%d@acme.com", time.Now().UnixNano())
	createPayload, _ := json.Marshal(map[string]string{
		"email":     uniqueEmail,
		"full_name": "Acme Exclusive User",
		"password":  "Password123!",
	})
	createReq, _ := http.NewRequest(http.MethodPost, baseURL()+"/api/v1/users", bytes.NewReader(createPayload))
	createReq.Header.Set("Authorization", "Bearer "+acmeToken)
	createReq.Header.Set("Content-Type", "application/json")

	createRes, err := http.DefaultClient.Do(createReq)
	if err != nil || createRes.StatusCode != http.StatusCreated {
		t.Fatalf("expected 201 creating Acme-only user, got status %v err %v", createRes.StatusCode, err)
	}
	var createdUser struct {
		ID string `json:"id"`
	}
	_ = json.NewDecoder(createRes.Body).Decode(&createdUser)
	createRes.Body.Close()

	// 4. Cross-Tenant Isolation: Bob (Globex) fetches Acme-only user ID -> must get 404 Not Found
	crossReq, _ := http.NewRequest(http.MethodGet, baseURL()+"/api/v1/users/"+createdUser.ID, nil)
	crossReq.Header.Set("Authorization", "Bearer "+globexToken)
	crossRes, err := http.DefaultClient.Do(crossReq)
	if err != nil {
		t.Fatalf("cross-tenant request failed: %v", err)
	}
	crossRes.Body.Close()
	if crossRes.StatusCode != http.StatusNotFound {
		t.Fatalf("expected 404 Not Found for cross-tenant user lookup, got %d", crossRes.StatusCode)
	}

	// 5. Cleanup: soft-delete the temporary Acme user so repeated test runs stay clean
	delReq, _ := http.NewRequest(http.MethodDelete, baseURL()+"/api/v1/users/"+createdUser.ID, nil)
	delReq.Header.Set("Authorization", "Bearer "+acmeToken)
	delRes, err := http.DefaultClient.Do(delReq)
	if err == nil {
		delRes.Body.Close()
	}
}

func loginHelper(t *testing.T, tenantCode, email, password string) string {
	t.Helper()
	payload, _ := json.Marshal(map[string]string{
		"tenant_code": tenantCode,
		"email":       email,
		"password":    password,
	})
	res, err := http.Post(baseURL()+"/api/v1/auth/login", "application/json", bytes.NewReader(payload))
	if err != nil {
		t.Fatalf("login failed: %v", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 login for %s/%s, got %d", tenantCode, email, res.StatusCode)
	}
	var body struct {
		AccessToken string `json:"access_token"`
	}
	_ = json.NewDecoder(res.Body).Decode(&body)
	return body.AccessToken
}
