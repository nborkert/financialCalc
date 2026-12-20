package main

// QA black-box tests for the kill switch's BUDGET_ID filter and IAM policy
// version 3 handling. They drive the HTTP handler from newMux against QA's
// own fake of the metadata server and the Cloud Run Admin API. The fake
// records every request, so "no IAM read" means no request of any kind,
// including no token fetch.

import (
	"encoding/base64"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

const qaBudget = "0a1b2c3d-4e5f-6789-abcd-ef0123456789"

type qaFake struct {
	mu     sync.Mutex
	policy string
	reqs   []string // "METHOD path?query"
	set    []byte
}

func (f *qaFake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.reqs = append(f.reqs, r.Method+" "+r.URL.Path+"?"+r.URL.RawQuery)
	switch {
	case r.URL.Path == "/tok":
		io.WriteString(w, `{"access_token":"T"}`)
	case strings.HasSuffix(r.URL.Path, ":getIamPolicy") && r.Method == http.MethodGet:
		io.WriteString(w, f.policy)
	case strings.HasSuffix(r.URL.Path, ":setIamPolicy") && r.Method == http.MethodPost:
		f.set, _ = io.ReadAll(r.Body)
		w.Write([]byte(`{}`))
	default:
		http.Error(w, "unexpected", http.StatusNotFound)
	}
}

func qaKill(t *testing.T, budgetID, policy string) (*qaFake, http.Handler) {
	t.Helper()
	f := &qaFake{policy: policy}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	cfg := config{Project: "proj-qa1", Region: "us-central1", Service: "first-paycheck", BudgetID: budgetID,
		APIBase: srv.URL, TokenURL: srv.URL + "/tok", Client: srv.Client()}
	return f, newMux(slog.New(slog.NewTextHandler(io.Discard, nil)), cfg)
}

// qaPush sends a push envelope; attrs == nil omits the attributes object.
func qaPush(h http.Handler, attrs map[string]any, cost, budget float64) int {
	data, _ := json.Marshal(map[string]any{"budgetDisplayName": "b", "costAmount": cost, "budgetAmount": budget, "currencyCode": "USD"})
	msg := map[string]any{"data": base64.StdEncoding.EncodeToString(data), "messageId": "1"}
	if attrs != nil {
		msg["attributes"] = attrs
	}
	env, _ := json.Marshal(map[string]any{"message": msg, "subscription": "s"})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(string(env))))
	return rec.Code
}

const qaPublic = `{"version":1,"etag":"E1","bindings":[{"role":"roles/run.invoker","members":["allUsers","user:keep@example.com"]}]}`

func TestQAKillBudgetFilterIgnoresWithoutAnyGoogleCall(t *testing.T) {
	cases := []struct {
		name  string
		attrs map[string]any
	}{
		{"other budget", map[string]any{"budgetId": "ffffffff-4e5f-6789-abcd-ef0123456789"}},
		{"attribute missing", map[string]any{"billingAccountId": "X"}},
		{"no attributes object", nil},
		{"empty id", map[string]any{"budgetId": ""}},
		{"padded id", map[string]any{"budgetId": " " + qaBudget}},
		{"upper-case id", map[string]any{"budgetId": strings.ToUpper(qaBudget)}},
		{"prefix of id", map[string]any{"budgetId": qaBudget[:35]}},
	}
	for _, c := range cases {
		f, h := qaKill(t, qaBudget, qaPublic)
		if code := qaPush(h, c.attrs, 1000, 5); code != http.StatusNoContent {
			t.Errorf("%s: status %d, want 204", c.name, code)
		}
		if len(f.reqs) != 0 {
			t.Errorf("%s: ignored message made Google calls %v", c.name, f.reqs)
		}
	}
	// Matching budget, under budget: also no call at all.
	f, h := qaKill(t, qaBudget, qaPublic)
	if code := qaPush(h, map[string]any{"budgetId": qaBudget}, 4.99, 5); code != http.StatusNoContent || len(f.reqs) != 0 {
		t.Errorf("under budget: status %d, calls %v", code, f.reqs)
	}
	// Budget amount 0 never acts.
	f, h = qaKill(t, qaBudget, qaPublic)
	if code := qaPush(h, map[string]any{"budgetId": qaBudget}, 10, 0); code != http.StatusNoContent || len(f.reqs) != 0 {
		t.Errorf("budget 0: status %d, calls %v", code, f.reqs)
	}
}

func TestQAKillMatchingBudgetActsExactlyOnce(t *testing.T) {
	f, h := qaKill(t, qaBudget, qaPublic)
	if code := qaPush(h, map[string]any{"budgetId": qaBudget}, 5, 5); code != http.StatusNoContent { // cost == budget acts
		t.Fatalf("status %d", code)
	}
	want := []string{"GET /tok?", "GET /v2/projects/proj-qa1/locations/us-central1/services/first-paycheck:getIamPolicy?options.requestedPolicyVersion=3",
		"POST /v2/projects/proj-qa1/locations/us-central1/services/first-paycheck:setIamPolicy?"}
	if strings.Join(f.reqs, "\n") != strings.Join(want, "\n") {
		t.Errorf("calls:\n%s\nwant:\n%s", strings.Join(f.reqs, "\n"), strings.Join(want, "\n"))
	}
	var body struct{ Policy iamPolicy }
	if err := json.Unmarshal(f.set, &body); err != nil {
		t.Fatal(err)
	}
	if body.Policy.Etag != "E1" || len(body.Policy.Bindings) != 1 || strings.Join(body.Policy.Bindings[0].Members, ",") != "user:keep@example.com" {
		t.Errorf("written policy %s", f.set)
	}
	// With BUDGET_ID unset, any budget acts (back-compat; deploy requires it).
	f, h = qaKill(t, "", qaPublic)
	qaPush(h, nil, 9, 5)
	if f.set == nil {
		t.Error("unset BUDGET_ID: over-budget message did not act")
	}
}

func TestQAKillPolicyVersion3(t *testing.T) {
	cases := []struct {
		name, policy string
		version      int // required version of the written policy (0 = 1 or 3 both fine)
		conds        int // conditional bindings that must survive
	}{
		{"v3 conditional public binding plus conditional viewer", `{"version":3,"etag":"E","bindings":[
			{"role":"roles/run.invoker","members":["allUsers"],"condition":{"title":"c1","expression":"request.time < timestamp('2030-01-01T00:00:00Z')"}},
			{"role":"roles/run.viewer","members":["user:v@example.com"],"condition":{"title":"c2","expression":"true"}}]}`, 3, 1},
		{"v3 only condition was on the removed public binding", `{"version":3,"etag":"E","bindings":[
			{"role":"roles/run.invoker","members":["allAuthenticatedUsers"],"condition":{"title":"c1","expression":"true"}},
			{"role":"roles/run.invoker","members":["user:k@example.com"]}]}`, 0, 0},
		{"v3 without conditions", `{"version":3,"etag":"E","bindings":[{"role":"roles/run.invoker","members":["allUsers","user:k@example.com"]}]}`, 0, 0},
		{"v1 reported but conditional invoker kept", `{"version":1,"etag":"E","bindings":[
			{"role":"roles/run.invoker","members":["allUsers"]},
			{"role":"roles/run.invoker","members":["user:k@example.com"],"condition":{"title":"c3","expression":"true"}}]}`, 3, 1},
	}
	for _, c := range cases {
		f, h := qaKill(t, qaBudget, c.policy)
		if code := qaPush(h, map[string]any{"budgetId": qaBudget}, 6, 5); code != http.StatusNoContent {
			t.Errorf("%s: status %d", c.name, code)
			continue
		}
		var body struct{ Policy iamPolicy }
		if err := json.Unmarshal(f.set, &body); err != nil {
			t.Errorf("%s: no write (%v)", c.name, err)
			continue
		}
		p := body.Policy
		if c.version != 0 && p.Version != c.version {
			t.Errorf("%s: written version %d, want %d", c.name, p.Version, c.version)
		}
		if p.Version != 0 && p.Version != 1 && p.Version != 3 {
			t.Errorf("%s: invalid version %d", c.name, p.Version)
		}
		if hasCondition(p) && p.Version != 3 {
			t.Errorf("%s: conditional binding written below v3", c.name)
		}
		n := 0
		for _, b := range p.Bindings {
			for _, m := range b.Members {
				if m == "allUsers" || m == "allAuthenticatedUsers" {
					t.Errorf("%s: public member %s survived", c.name, m)
				}
			}
			if s := strings.TrimSpace(string(b.Condition)); s != "" && s != "null" {
				n++
			}
		}
		if n != c.conds || p.Etag != "E" {
			t.Errorf("%s: conditions kept %d (want %d), etag %q: %s", c.name, n, c.conds, p.Etag, f.set)
		}
	}
}

func TestQAKillConfigBudgetID(t *testing.T) {
	env := func(id string) func(string) string {
		return func(k string) string {
			return map[string]string{"TARGET_PROJECT": "proj-qa1", "TARGET_REGION": "us-central1", "TARGET_SERVICE": "first-paycheck", "BUDGET_ID": id}[k]
		}
	}
	for id, ok := range map[string]bool{
		"": true, qaBudget: true, strings.ToUpper(qaBudget): false, qaBudget[:35]: false, qaBudget + "0": false,
		"billingAccounts/X/budgets/" + qaBudget: false, "0a1b2c3d-4e5f-6789-abcd-ef012345678g": false,
	} {
		if _, err := configFromEnv(env(id)); (err == nil) != ok {
			t.Errorf("BUDGET_ID=%q: err=%v, want ok=%v", id, err, ok)
		}
	}
}

func TestQAKillHostileRequestsNeverCallGoogle(t *testing.T) {
	f, h := qaKill(t, qaBudget, qaPublic)
	bodies := []string{"", "{", "null", `{"message":{"data":"!!!"}}`, `{"message":{"data":"bnVsbA=="}}`, strings.Repeat(" ", 70<<10) + "{}"}
	for _, b := range bodies {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(b)))
		if rec.Code != http.StatusNoContent {
			t.Errorf("body %.20q: status %d, want 204", b, rec.Code)
		}
	}
	for _, m := range []string{http.MethodGet, http.MethodPut, http.MethodDelete} {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(m, "/", strings.NewReader("{}")))
		if rec.Code/100 == 2 {
			t.Errorf("%s /: status %d", m, rec.Code)
		}
	}
	if len(f.reqs) != 0 {
		t.Errorf("hostile requests made Google calls: %v", f.reqs)
	}
}
