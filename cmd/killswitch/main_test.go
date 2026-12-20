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
	query   string // last getIamPolicy query string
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
		f.query = r.URL.RawQuery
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
	f, h, _ := setupBudget(t, policy, "")
	return f, h
}

// setupBudget is setup with BUDGET_ID set (when budgetID != ""); it also
// returns the log output.
func setupBudget(t *testing.T, policy, budgetID string) (*fakeGoogle, http.Handler, *strings.Builder) {
	t.Helper()
	f := &fakeGoogle{policy: policy}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	cfg := config{
		Project: "my-project", Region: "us-central1", Service: "first-paycheck", BudgetID: budgetID,
		APIBase: srv.URL, TokenURL: srv.URL + "/token", Client: srv.Client(),
	}
	logs := &strings.Builder{}
	return f, newMux(slog.New(slog.NewTextHandler(logs, nil)), cfg), logs
}

func push(t *testing.T, h http.Handler, notification string) *httptest.ResponseRecorder {
	t.Helper()
	return pushFrom(t, h, "b-1", notification)
}

// pushFrom delivers a notification whose budgetId attribute is budgetID
// ("" = attribute absent).
func pushFrom(t *testing.T, h http.Handler, budgetID, notification string) *httptest.ResponseRecorder {
	t.Helper()
	attrs := map[string]string{"schemaVersion": "1.0"}
	if budgetID != "" {
		attrs["budgetId"] = budgetID
	}
	env, _ := json.Marshal(map[string]any{
		"message": map[string]any{
			"data":       base64.StdEncoding.EncodeToString([]byte(notification)),
			"attributes": attrs,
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
	if c, err := configFromEnv(func(k string) string { return env[k] }); err != nil || c.BudgetID != "" {
		t.Fatalf("valid config rejected: %v (BudgetID %q)", err, c.BudgetID)
	}
	env["BUDGET_ID"] = testBudget
	if c, err := configFromEnv(func(k string) string { return env[k] }); err != nil || c.BudgetID != testBudget {
		t.Fatalf("BUDGET_ID not accepted: %v (BudgetID %q)", err, c.BudgetID)
	}
	for _, bad := range []string{strings.ToUpper(testBudget), "b-1", testBudget + "0", testBudget[:35],
		testBudget[:35] + "g", testBudget[:35] + "\n", "../../../../../../../../../../../../../../../../../.."} {
		e := map[string]string{"BUDGET_ID": bad}
		for kk, v := range env {
			if kk != "BUDGET_ID" {
				e[kk] = v
			}
		}
		if _, err := configFromEnv(func(k string) string { return e[k] }); err == nil {
			t.Errorf("BUDGET_ID=%q accepted", bad)
		}
	}
	delete(env, "BUDGET_ID")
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

const testBudget = "4d8de967-2609-4378-87ac-66535fe3fc95"

// SEC-L5: with BUDGET_ID set, only that budget's notifications count.
func TestBudgetIDFilter(t *testing.T) {
	tests := []struct {
		name, want, from string
		write            bool
		log              string
	}{
		{"matching budget acts", testBudget, testBudget, true, "public access removed"},
		{"other budget ignored", testBudget, "11111111-2222-3333-4444-555555555555", false, "ignoring notification from another budget"},
		{"missing attribute ignored", testBudget, "", false, "ignoring notification from another budget"},
		{"case differs: ignored", testBudget, strings.ToUpper(testBudget), false, "ignoring notification from another budget"},
		{"unset BUDGET_ID acts on any", "", "b-1", true, "public access removed"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, h, logs := setupBudget(t, publicPolicy, tc.want)
			rec := pushFrom(t, h, tc.from, notification(6, 5))
			if rec.Code != http.StatusNoContent {
				t.Errorf("status %d, want 204", rec.Code)
			}
			if wrote := f.set != nil; wrote != tc.write {
				t.Errorf("setIamPolicy called = %v, want %v", wrote, tc.write)
			}
			if !tc.write && f.gets != 0 {
				t.Errorf("ignored message still read the policy (%d gets)", f.gets)
			}
			if !strings.Contains(logs.String(), tc.log) {
				t.Errorf("log missing %q:\n%s", tc.log, logs)
			}
		})
	}
}

// SEC-L7: the policy is read at version 3 and written at version 3 when it
// has conditions, so conditional bindings are never flattened or rejected.
func TestPolicyVersion3(t *testing.T) {
	tests := []struct {
		name, policy string
		wantVersion  string
		keep         []string
	}{
		{"conditional binding at v3", `{"version":3,"etag":"e3","bindings":[
		  {"role":"roles/run.invoker","members":["allUsers","user:a@example.com"]},
		  {"role":"roles/run.invoker","members":["allAuthenticatedUsers","user:b@example.com"],"condition":{"title":"office","expression":"true"}}]}`,
			`"version":3`, []string{`"etag":"e3"`, `"condition":{"title":"office"`, `user:a@example.com`, `user:b@example.com`}},
		{"server says v1 but has a condition", `{"version":1,"etag":"e1","bindings":[
		  {"role":"roles/run.invoker","members":["allUsers"]},
		  {"role":"roles/run.viewer","members":["user:c@example.com"],"condition":{"title":"t","expression":"true"}}]}`,
			`"version":3`, []string{`"condition":{"title":"t"`}},
		{"no conditions keeps v1", publicPolicy, `"version":1`, []string{`"etag":"BwXyz="`}},
		{"null condition is no condition", `{"version":1,"etag":"e4","bindings":[{"role":"roles/run.invoker","members":["allUsers","user:d@example.com"],"condition":null}]}`,
			`"version":1`, []string{`user:d@example.com`}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			f, h := setup(t, tc.policy)
			if rec := push(t, h, notification(5, 5)); rec.Code != http.StatusNoContent {
				t.Fatalf("status %d", rec.Code)
			}
			if f.query != "options.requestedPolicyVersion=3" {
				t.Errorf("getIamPolicy query = %q", f.query)
			}
			s := string(f.set)
			if !strings.Contains(s, tc.wantVersion) {
				t.Errorf("written policy lacks %s: %s", tc.wantVersion, s)
			}
			for _, w := range tc.keep {
				if !strings.Contains(s, w) {
					t.Errorf("written policy lost %s: %s", w, s)
				}
			}
			for _, bad := range []string{`"allUsers"`, `"allAuthenticatedUsers"`} {
				if strings.Contains(s, bad) {
					t.Errorf("written policy still has %s: %s", bad, s)
				}
			}
		})
	}
}

func TestHasCondition(t *testing.T) {
	for _, tc := range []struct {
		cond string
		want bool
	}{{"", false}, {"null", false}, {" null ", false}, {`{"expression":"true"}`, true}} {
		p := iamPolicy{Bindings: []iamBinding{{Role: "r"}, {Role: "s", Condition: json.RawMessage(tc.cond)}}}
		if got := hasCondition(p); got != tc.want {
			t.Errorf("condition %q: hasCondition = %v, want %v", tc.cond, got, tc.want)
		}
	}
	if hasCondition(iamPolicy{}) {
		t.Error("empty policy has a condition")
	}
}
