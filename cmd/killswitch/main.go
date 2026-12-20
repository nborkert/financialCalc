// Command killswitch takes the First Paycheck Planner service off the public
// internet when its budget is spent (the automatic form of
// deploy/kill-switch.sh; see deploy/README.md, step 7).
//
// It is a private Cloud Run service. A Pub/Sub push subscription on the
// budget's topic POSTs each budget notification to it. When the
// notification's costAmount reaches its budgetAmount, it removes allUsers
// (and allAuthenticatedUsers) from the target service's roles/run.invoker
// binding. Google's front end then answers every request with a small 403
// before any instance runs, so CPU and egress cost stop.
//
// Configuration (environment):
//
//	TARGET_PROJECT  project id of the service to protect (required)
//	TARGET_REGION   its region (required)
//	TARGET_SERVICE  its name (required)
//	PORT            listen port (default 8080; Cloud Run sets it)
//
// Its service account needs only run.services.getIamPolicy and
// run.services.setIamPolicy on the target service. It never turns public
// access back on: run `deploy/kill-switch.sh restore` for that.
package main

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"
)

const (
	defaultAPIBase  = "https://run.googleapis.com"
	defaultTokenURL = "http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/token"
	invokerRole     = "roles/run.invoker"
	maxBody         = 64 << 10
)

// publicMembers are the principals that make a Cloud Run service public.
var publicMembers = []string{"allUsers", "allAuthenticatedUsers"}

var (
	projectRE  = regexp.MustCompile(`^[a-z][a-z0-9-]{4,28}[a-z0-9]$`)
	nameRE     = regexp.MustCompile(`^[a-z][a-z0-9-]{0,48}[a-z0-9]$`)
	budgetIDRE = regexp.MustCompile(`^[0-9a-f-]{36}$`)
)

func main() {
	log := slog.New(newHandler(os.Stdout))
	cfg, err := configFromEnv(os.Getenv)
	if err != nil {
		log.Error("bad configuration", slog.String("err", err.Error()))
		os.Exit(2)
	}
	if err := serve(log, cfg); err != nil {
		log.Error("killswitch stopped", slog.String("err", err.Error()))
		os.Exit(1)
	}
}

// newHandler writes JSON logs with Cloud Logging field names.
func newHandler(w io.Writer) slog.Handler {
	return slog.NewJSONHandler(w, &slog.HandlerOptions{
		Level: slog.LevelInfo,
		ReplaceAttr: func(groups []string, a slog.Attr) slog.Attr {
			if len(groups) == 0 {
				switch a.Key {
				case slog.LevelKey:
					a.Key = "severity"
				case slog.MessageKey:
					a.Key = "message"
				}
			}
			return a
		},
	})
}

// config says which service to protect and how to reach Google's APIs.
type config struct {
	Project, Region, Service string
	// BudgetID, when set, is the only budget whose notifications count:
	// messages whose budgetId attribute differs are logged and ignored.
	BudgetID string
	APIBase  string // Cloud Run Admin API; overridden in tests
	TokenURL string // metadata server token endpoint; overridden in tests
	Client   *http.Client
}

func configFromEnv(getenv func(string) string) (config, error) {
	c := config{
		Project:  getenv("TARGET_PROJECT"),
		Region:   getenv("TARGET_REGION"),
		Service:  getenv("TARGET_SERVICE"),
		BudgetID: getenv("BUDGET_ID"),
		APIBase:  defaultAPIBase,
		TokenURL: defaultTokenURL,
		Client:   &http.Client{Timeout: 20 * time.Second},
	}
	if !projectRE.MatchString(c.Project) {
		return c, fmt.Errorf("TARGET_PROJECT is not a valid project id: %q", c.Project)
	}
	if !nameRE.MatchString(c.Region) {
		return c, fmt.Errorf("TARGET_REGION is not a valid region: %q", c.Region)
	}
	if !nameRE.MatchString(c.Service) {
		return c, fmt.Errorf("TARGET_SERVICE is not a valid service name: %q", c.Service)
	}
	if c.BudgetID != "" && !budgetIDRE.MatchString(c.BudgetID) {
		return c, fmt.Errorf("BUDGET_ID is not a valid budget id: %q", c.BudgetID)
	}
	return c, nil
}

func port() string {
	p := os.Getenv("PORT")
	if n, err := strconv.Atoi(p); err == nil && n > 0 && n < 65536 {
		return p
	}
	return "8080"
}

func serve(log *slog.Logger, cfg config) error {
	srv := &http.Server{
		Addr:              net.JoinHostPort("", port()),
		Handler:           newMux(log, cfg),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      60 * time.Second,
		IdleTimeout:       60 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(log.Handler(), slog.LevelWarn),
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	errc := make(chan error, 1)
	go func() { errc <- srv.ListenAndServe() }()
	log.Info("killswitch listening", slog.String("target", cfg.servicePath()))
	select {
	case err := <-errc:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdown); err != nil {
		return err
	}
	if err := <-errc; !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func newMux(log *slog.Logger, cfg config) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /", func(w http.ResponseWriter, r *http.Request) { handlePush(w, r, log, cfg) })
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) { io.WriteString(w, "ok\n") })
	return mux
}

// pushEnvelope is the body of a Pub/Sub push request.
type pushEnvelope struct {
	Message struct {
		Data       string            `json:"data"`
		Attributes map[string]string `json:"attributes"`
		MessageID  string            `json:"messageId"`
	} `json:"message"`
	Subscription string `json:"subscription"`
}

// budgetNotification is the JSON Cloud Billing publishes for a budget.
// It is sent several times a day, not only when a threshold is crossed.
type budgetNotification struct {
	BudgetDisplayName string  `json:"budgetDisplayName"`
	CostAmount        float64 `json:"costAmount"`
	BudgetAmount      float64 `json:"budgetAmount"`
	CurrencyCode      string  `json:"currencyCode"`
	CostIntervalStart string  `json:"costIntervalStart"`
}

// handlePush acks (2xx) everything it can't or needn't act on, so Pub/Sub
// doesn't redeliver it forever, and answers 500 only when taking the
// service private failed, so Pub/Sub retries.
func handlePush(w http.ResponseWriter, r *http.Request, log *slog.Logger, cfg config) {
	var env pushEnvelope
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBody)).Decode(&env); err != nil {
		log.Warn("dropping unreadable push request", slog.String("err", err.Error()))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	data, err := base64.StdEncoding.DecodeString(env.Message.Data)
	var n budgetNotification
	if err == nil {
		err = json.Unmarshal(data, &n)
	}
	if err != nil {
		log.Warn("dropping message that isn't a budget notification",
			slog.String("messageId", env.Message.MessageID), slog.String("err", err.Error()))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	attrs := []any{
		slog.String("messageId", env.Message.MessageID),
		slog.String("budget", n.BudgetDisplayName),
		slog.String("budgetId", env.Message.Attributes["budgetId"]),
		slog.Float64("cost", n.CostAmount),
		slog.Float64("budgetAmount", n.BudgetAmount),
		slog.String("currency", n.CurrencyCode),
		slog.String("intervalStart", n.CostIntervalStart),
	}
	if id := env.Message.Attributes["budgetId"]; cfg.BudgetID != "" && id != cfg.BudgetID {
		log.Warn("ignoring notification from another budget", append(attrs, slog.String("wantBudgetId", cfg.BudgetID))...)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	if n.BudgetAmount <= 0 || n.CostAmount < n.BudgetAmount {
		log.Info("under budget; no action", attrs...)
		w.WriteHeader(http.StatusNoContent)
		return
	}
	changed, err := disablePublicAccess(r.Context(), cfg)
	if err != nil {
		log.Error("over budget, but removing public access failed; Pub/Sub will retry",
			append(attrs, slog.String("err", err.Error()))...)
		http.Error(w, "kill switch failed", http.StatusInternalServerError)
		return
	}
	if changed {
		log.Warn("over budget: public access removed", append(attrs, slog.String("target", cfg.servicePath()))...)
	} else {
		log.Info("over budget: service already private", attrs...)
	}
	w.WriteHeader(http.StatusNoContent)
}

func (c config) servicePath() string {
	return "projects/" + c.Project + "/locations/" + c.Region + "/services/" + c.Service
}

// iamPolicy mirrors google.iam.v1.Policy. setIamPolicy replaces the whole
// policy, so every field must round-trip unchanged.
type iamPolicy struct {
	Version      int             `json:"version,omitempty"`
	Bindings     []iamBinding    `json:"bindings,omitempty"`
	AuditConfigs json.RawMessage `json:"auditConfigs,omitempty"`
	Etag         string          `json:"etag,omitempty"`
}

type iamBinding struct {
	Role      string          `json:"role"`
	Members   []string        `json:"members,omitempty"`
	Condition json.RawMessage `json:"condition,omitempty"`
}

// removePublic drops public members from every invoker binding, with or
// without a condition, removes bindings left empty, and reports whether
// anything changed.
func removePublic(p *iamPolicy) bool {
	changed := false
	kept := p.Bindings[:0]
	for _, b := range p.Bindings {
		if b.Role == invokerRole {
			before := len(b.Members)
			b.Members = slices.DeleteFunc(b.Members, func(m string) bool { return slices.Contains(publicMembers, m) })
			if len(b.Members) != before {
				changed = true
			}
			if len(b.Members) == 0 {
				continue
			}
		}
		kept = append(kept, b)
	}
	p.Bindings = kept
	return changed
}

// hasCondition reports whether any binding carries an IAM condition.
func hasCondition(p iamPolicy) bool {
	return slices.ContainsFunc(p.Bindings, func(b iamBinding) bool {
		c := strings.TrimSpace(string(b.Condition))
		return c != "" && c != "null"
	})
}

// disablePublicAccess removes public invokers from the target service. The
// policy's etag makes the write fail, not clobber, if the policy changed in
// between; Pub/Sub's retry then starts over.
func disablePublicAccess(ctx context.Context, cfg config) (bool, error) {
	token, err := accessToken(ctx, cfg)
	if err != nil {
		return false, err
	}
	base := cfg.APIBase + "/v2/" + cfg.servicePath()
	var p iamPolicy
	// Version 3 returns conditional bindings in full; an older view of a
	// policy with conditions can't be written back.
	if err := call(ctx, cfg, token, http.MethodGet, base+":getIamPolicy?options.requestedPolicyVersion=3", nil, &p); err != nil {
		return false, fmt.Errorf("getIamPolicy: %w", err)
	}
	if !removePublic(&p) {
		return false, nil
	}
	if hasCondition(p) {
		p.Version = 3 // required when writing conditional bindings
	}
	body, err := json.Marshal(map[string]any{"policy": p})
	if err != nil {
		return false, err
	}
	if err := call(ctx, cfg, token, http.MethodPost, base+":setIamPolicy", body, nil); err != nil {
		return false, fmt.Errorf("setIamPolicy: %w", err)
	}
	return true, nil
}

// accessToken gets the service account's OAuth token from the metadata server.
func accessToken(ctx context.Context, cfg config) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.TokenURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Metadata-Flavor", "Google")
	var t struct {
		AccessToken string `json:"access_token"`
	}
	if err := do(cfg, req, &t); err != nil {
		return "", fmt.Errorf("metadata token: %w", err)
	}
	if t.AccessToken == "" {
		return "", errors.New("metadata token: empty access_token")
	}
	return t.AccessToken, nil
}

func call(ctx context.Context, cfg config, token, method, u string, body []byte, out any) error {
	req, err := http.NewRequestWithContext(ctx, method, u, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return do(cfg, req, out)
}

func do(cfg config, req *http.Request, out any) error {
	resp, err := cfg.Client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode/100 != 2 {
		if len(b) > 300 {
			b = b[:300]
		}
		return fmt.Errorf("HTTP %d: %s", resp.StatusCode, bytes.TrimSpace(b))
	}
	if out == nil {
		return nil
	}
	return json.Unmarshal(b, out)
}
