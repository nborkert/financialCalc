package main

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
)

// fakeGoogle stands in for the metadata server and the Cloud Run Admin API.
type fakeGoogle struct {
	mu      sync.Mutex
	policy  string // JSON returned by getIamPolicy
	getCode int    // status for getIamPolicy (0 = 200)
	setCode int    // status for setIamPolicy (0 = 200)
	set     []byte // last setIamPolicy body
	gets    int
	tokens  int
}

func (f *fakeGoogle) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	const svc = "/v2/projects/my-project/locations/us-central1/services/first-paycheck"
	switch {
	case r.URL.Path == "/token":
		if r.Header.Get("Metadata-Flavor") != "Google" {
			http.Error(w, "missing Metadata-Flavor", http.StatusForbidden)
			return
		}
		f.tokens++
		io.WriteString(w, `{"access_token":"tok","expires_in":3600,"token_type":"Bearer"}`)
	case r.Header.Get("Authorization") != "Bearer tok":
		http.Error(w, "no token", http.StatusUnauthorized)
	case r.Method == http.MethodGet && r.URL.Path == svc+":getIamPolicy":
		f.gets++
		if f.getCode != 0 {
			http.Error(w, `{"error":"denied"}`, f.getCode)
			return
		}
		io.WriteString(w, f.policy)
	case r.Method == http.MethodPost && r.URL.Path == svc+":setIamPolicy":
		f.set, _ = io.ReadAll(r.Body)
		if f.setCode != 0 {
			http.Error(w, `{"error":"conflict"}`, f.setCode)
			return
		}
		w.Write(f.set)
	default:
		http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
	}
}

func setup(t *testing.T, policy string) (*fakeGoogle, http.Handler) {
	t.Helper()
	f := &fakeGoogle{policy: policy}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	cfg := config{
		Project: "my-project", Region: "us-central1", Service: "first-paycheck",
		APIBase: srv.URL, TokenURL: srv.URL + "/token", Client: srv.Client(),
	}
	return f, newMux(slog.New(slog.NewTextHandler(io.Discard, nil)), cfg)
}

func push(t *testing.T, h http.Handler, notification string) *httptest.ResponseRecorder {
	t.Helper()
	env, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"data":       base64.StdEncoding.EncodeToString([]byte(notification)),
			"attributes": map[string]string{"budgetId": "b-1", "schemaVersion": "1.0"},
			"messageId":  "m-1",
		},
		"subscription": "projects/my-project/subscriptions/fpp-budget-killswitch",
	})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(env))))
	return rec
}

const publicPolicy = `{"version":1,"etag":"BwXyz=","bindings":[
 {"role":"roles/run.invoker","members":["allUsers","serviceAccount:other@my-project.iam.gserviceaccount.com"]},
 {"role":"projects/my-project/roles/fppKillSwitch","members":["serviceAccount:fpp-killswitch@my-project.iam.gserviceaccount.com"]}]}`

func notification(cost, budget float64) string {
	b, _ := json.Marshal(map[string]any{
		"budgetDisplayName": "first-paycheck", "costAmount": cost, "budgetAmount": budget,
		"budgetAmountType": "SPECIFIED_AMOUNT", "currencyCode": "USD",
		"costIntervalStart": "2026-12-01T08:00:00Z", "alertThresholdExceeded": 1.0,
	})
	return string(b)
}

func TestUnderBudgetDoesNothing(t *testing.T) {
	f, h := setup(t, publicPolicy)
	for _, cost := range []float64{0, 2.5, 4.99} {
		if rec := push(t, h, notification(cost, 5)); rec.Code != http.StatusNoContent {
			t.Fatalf("cost %v: status %d, want 204", cost, rec.Code)
		}
	}
	if f.tokens != 0 || f.gets != 0 || f.set != nil {
		t.Fatalf("under budget should call no API: tokens=%d gets=%d set=%s", f.tokens, f.gets, f.set)
	}
}

func TestOverBudgetRemovesOnlyPublicAccess(t *testing.T) {
	for _, cost := range []float64{5, 7.31} {
		f, h := setup(t, publicPolicy)
		if rec := push(t, h, notification(cost, 5)); rec.Code != http.StatusNoContent {
			t.Fatalf("cost %v: status %d, want 204: %s", cost, rec.Code, rec.Body)
		}
		var got struct{ Policy iamPolicy }
		if err := json.Unmarshal(f.set, &got); err != nil {
			t.Fatalf("setIamPolicy body %q: %v", f.set, err)
		}
		p := got.Policy
		if p.Etag != "BwXyz=" || p.Version != 1 {
			t.Errorf("etag/version not preserved: %+v", p)
		}
		if len(p.Bindings) != 2 {
			t.Fatalf("bindings = %+v, want 2", p.Bindings)
		}
		inv := p.Bindings[0]
		if inv.Role != invokerRole || slices.Contains(inv.Members, "allUsers") ||
			!slices.Contains(inv.Members, "serviceAccount:other@my-project.iam.gserviceaccount.com") {
			t.Errorf("invoker binding = %+v, want allUsers removed and others kept", inv)
		}
		if p.Bindings[1].Role != "projects/my-project/roles/fppKillSwitch" {
			t.Errorf("other binding lost: %+v", p.Bindings[1])
		}
	}
}

func TestEmptyInvokerBindingIsDropped(t *testing.T) {
	f, h := setup(t, `{"etag":"e1","bindings":[{"role":"roles/run.invoker","members":["allUsers","allAuthenticatedUsers"]}]}`)
	if rec := push(t, h, notification(9, 5)); rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	var got struct{ Policy iamPolicy }
	json.Unmarshal(f.set, &got)
	if len(got.Policy.Bindings) != 0 || got.Policy.Etag != "e1" {
		t.Fatalf("policy = %+v, want no bindings and etag kept", got.Policy)
	}
}

func TestConditionsAndAuditConfigsRoundTrip(t *testing.T) {
	f, h := setup(t, `{"version":3,"etag":"e2","auditConfigs":[{"service":"allServices"}],"bindings":[
	  {"role":"roles/run.invoker","members":["allUsers"]},
	  {"role":"roles/run.viewer","members":["user:a@example.com"],"condition":{"title":"t","expression":"true"}}]}`)
	push(t, h, notification(5, 5))
	s := string(f.set)
	for _, want := range []string{`"version":3`, `"auditConfigs":[{"service":"allServices"}]`, `"condition":{"title":"t","expression":"true"}`} {
		if !strings.Contains(s, want) {
			t.Errorf("setIamPolicy body lost %s: %s", want, s)
		}
	}
}

func TestAlreadyPrivateMakesNoWrite(t *testing.T) {
	f, h := setup(t, `{"etag":"e","bindings":[{"role":"roles/run.invoker","members":["serviceAccount:x@my-project.iam.gserviceaccount.com"]}]}`)
	if rec := push(t, h, notification(6, 5)); rec.Code != http.StatusNoContent {
		t.Fatalf("status %d", rec.Code)
	}
	if f.gets != 1 || f.set != nil {
		t.Fatalf("gets=%d set=%s, want one read and no write", f.gets, f.set)
	}
}

func TestAPIFailureAsksPubSubToRetry(t *testing.T) {
	for _, tc := range []struct {
		name     string
		get, set int
	}{
		{"read denied", http.StatusForbidden, 0},
		{"write conflict", 0, http.StatusConflict},
	} {
		f, h := setup(t, publicPolicy)
		f.getCode, f.setCode = tc.get, tc.set
		if rec := push(t, h, notification(5, 5)); rec.Code != http.StatusInternalServerError {
			t.Errorf("%s: status %d, want 500 so Pub/Sub redelivers", tc.name, rec.Code)
		}
	}
}

func TestBadMessagesAreAcked(t *testing.T) {
	_, h := setup(t, publicPolicy)
	for name, body := range map[string]string{
		"not json":       "{",
		"bad base64":     `{"message":{"data":"%%%"}}`,
		"data not json":  `{"message":{"data":"` + base64.StdEncoding.EncodeToString([]byte("hi")) + `"}}`,
		"zero budget":    `{"message":{"data":"` + base64.StdEncoding.EncodeToString([]byte(notification(3, 0))) + `"}}`,
		"oversized body": `{"message":{"data":"` + strings.Repeat("A", maxBody) + `"}}`,
	} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if rec.Code != http.StatusNoContent {
			t.Errorf("%s: status %d, want 204 (ack, no retry loop)", name, rec.Code)
		}
	}
}

func TestOnlyPostAndHealth(t *testing.T) {
	_, h := setup(t, publicPolicy)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET / = %d, want 405", rec.Code)
	}
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/health", nil))
	if rec.Code != http.StatusOK {
		t.Errorf("GET /health = %d, want 200", rec.Code)
	}
}

func TestConfigFromEnv(t *testing.T) {
	env := map[string]string{"TARGET_PROJECT": "my-project", "TARGET_REGION": "us-central1", "TARGET_SERVICE": "first-paycheck"}
	if _, err := configFromEnv(func(k string) string { return env[k] }); err != nil {
		t.Fatalf("valid config rejected: %v", err)
	}
	for k, bad := range map[string]string{"TARGET_PROJECT": "", "TARGET_REGION": "us/central1", "TARGET_SERVICE": "x/../y"} {
		e := map[string]string{}
		for kk, v := range env {
			e[kk] = v
		}
		e[k] = bad
		if _, err := configFromEnv(func(k string) string { return e[k] }); err == nil {
			t.Errorf("%s=%q accepted", k, bad)
		}
	}
}
