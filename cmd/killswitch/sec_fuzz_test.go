package main

// Security fuzz test (docs/SECURITY_REVIEW.md §6): forged or malformed push
// bodies and odd IAM policies. The handler must never panic, must answer
// only 204 or 500, must write a policy only for a decodable over-budget
// notification, and a written policy may only lose public members: it never
// gains a member, a binding or a role, and keeps its etag.

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
)

func members(p iamPolicy) map[string]bool {
	out := map[string]bool{}
	for _, b := range p.Bindings {
		for _, m := range b.Members {
			out[b.Role+"\x00"+m] = true
		}
	}
	return out
}

func FuzzSecPush(f *testing.F) {
	over := base64.StdEncoding.EncodeToString([]byte(notification(10, 5)))
	for _, s := range []struct{ body, policy string }{
		{`{"message":{"data":"` + over + `"}}`, publicPolicy},
		{`{"message":{"data":"` + over + `"}}`, `{"bindings":[{"role":"roles/run.invoker","members":["allUsers","allUsers"]}]}`},
		{`{"message":{"data":"` + over + `"}}`, `{"bindings":[{"role":"roles/run.invoker","members":["allUsers"],"condition":{"title":"x"}}],"etag":"e"}`},
		{`{"message":{"data":"eyJjb3N0QW1vdW50IjoxZTMwOCwiYnVkZ2V0QW1vdW50IjoxfQ=="}}`, publicPolicy},
		{`{"message":{"data":"eyJjb3N0QW1vdW50IjotMSwiYnVkZ2V0QW1vdW50IjotMn0="}}`, publicPolicy},
		{`{"message":{"data":"!!"}}`, publicPolicy},
		{strings.Repeat("[", 70000), publicPolicy},
		{`{"message":{"data":"` + over + `"}}`, `not json`},
		{`{"message":{"data":"` + over + `"}}`, `{"bindings":null}`},
		{`{"message":{"data":"` + over + `","attributes":{"budgetId":"` + testBudget + `"}}}`, publicPolicy},
		{`{"message":{"data":"` + over + `","attributes":{"budgetId":"` + testBudget + `"}} `, publicPolicy},
		{`{"message":{"data":"` + over + `","attributes":{"budgetId":"other"}}}`, publicPolicy},
	} {
		f.Add(s.body, s.policy)
	}
	f.Fuzz(func(t *testing.T, body, policy string) {
		want := ""
		if len(body)%2 == 0 { // half the runs filter on BUDGET_ID (SEC-L5)
			want = testBudget
		}
		fg, h, _ := setupBudget(t, policy, want)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
		if rec.Code != http.StatusNoContent && rec.Code != http.StatusInternalServerError {
			t.Fatalf("status %d", rec.Code)
		}
		fg.mu.Lock()
		set := fg.set
		fg.mu.Unlock()
		if set == nil {
			return
		}
		// A write happened: the push must have been a real over-budget notice.
		var env pushEnvelope
		if err := json.Unmarshal([]byte(body), &env); err != nil {
			// json.Decoder accepts trailing data after the first value.
			if err := json.NewDecoder(strings.NewReader(body)).Decode(&env); err != nil {
				t.Fatalf("policy written for an unreadable body")
			}
		}
		if want != "" && env.Message.Attributes["budgetId"] != want {
			t.Fatalf("policy written for budget %q, want only %q", env.Message.Attributes["budgetId"], want)
		}
		data, err := base64.StdEncoding.DecodeString(env.Message.Data)
		var n budgetNotification
		if err == nil {
			err = json.Unmarshal(data, &n)
		}
		if err != nil || n.BudgetAmount <= 0 || n.CostAmount < n.BudgetAmount {
			t.Fatalf("policy written for %q (err %v)", data, err)
		}
		var before iamPolicy
		if json.Unmarshal([]byte(policy), &before) != nil {
			t.Fatal("policy written although getIamPolicy returned garbage")
		}
		var req struct{ Policy iamPolicy }
		if err := json.Unmarshal(set, &req); err != nil {
			t.Fatalf("setIamPolicy body: %v", err)
		}
		after := req.Policy
		if after.Etag != before.Etag {
			t.Fatalf("etag changed: %q -> %q", before.Etag, after.Etag)
		}
		was := members(before)
		for k := range members(after) {
			if !was[k] {
				t.Fatalf("member added: %q", k)
			}
		}
		for _, b := range after.Bindings {
			if b.Role == invokerRole {
				for _, m := range b.Members {
					if slices.Contains(publicMembers, m) {
						t.Fatalf("public member %q kept", m)
					}
				}
			}
		}
	})
}
