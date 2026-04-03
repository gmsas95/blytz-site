package http

import (
	"bytes"
	"context"
	"encoding/json"
	stdhttp "net/http"
	"net/http/httptest"
	"testing"

	"github.com/blytz-site/control-plane/internal/config"
	stripeinfra "github.com/blytz-site/control-plane/internal/infrastructure/stripe"
)

func TestHealthz(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	req := httptest.NewRequest(stdhttp.MethodGet, "/healthz", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}

	var body healthResponse
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if body.Status != "ok" {
		t.Fatalf("expected status ok, got %q", body.Status)
	}

	if body.Env != "test" {
		t.Fatalf("expected env test, got %q", body.Env)
	}
}

func TestListTemplates(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	req := httptest.NewRequest(stdhttp.MethodGet, "/api/v1/templates", nil)
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200, got %d", res.Code)
	}

	var body struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &body); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if len(body.Items) != 3 {
		t.Fatalf("expected 3 templates, got %d", len(body.Items))
	}
}

func TestCreateSite(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	_, err = app.Billing.HandleStripeWebhook(context.Background(), []byte(`{
		"id":"evt_seed",
		"type":"customer.subscription.created",
		"data":{"object":{
			"id":"sub_123",
			"customer":"cus_123",
			"status":"active",
			"current_period_start":1710000000,
			"current_period_end":1712592000,
			"cancel_at_period_end":false,
			"metadata":{"plan_code":"creator","user_id":"user_123"},
			"items":{"data":[{"price":{"currency":"myr","unit_amount":4900}}]}
		}}
	}`))
	if err != nil {
		t.Fatalf("failed to seed subscription: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	body := []byte(`{"name":"Kedai Nur","slug":"kedai-nur","template_code":"marketing","plan_code":"creator","subscription_id":"sub_123"}`)
	req := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/sites", bytes.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", res.Code, res.Body.String())
	}

	var payload struct {
		Item struct {
			Slug         string `json:"slug"`
			SiteURL      string `json:"site_url"`
			Status       string `json:"status"`
			TemplateCode string `json:"template_code"`
		} `json:"item"`
		ProvisionJob struct {
			SiteID string `json:"site_id"`
			Status string `json:"status"`
		} `json:"provision_job"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if payload.Item.Slug != "kedai-nur" {
		t.Fatalf("expected slug kedai-nur, got %q", payload.Item.Slug)
	}

	if payload.Item.SiteURL != "https://kedai-nur.blytz.site" {
		t.Fatalf("unexpected site url: %q", payload.Item.SiteURL)
	}

	if payload.Item.TemplateCode != "marketing" {
		t.Fatalf("expected marketing template, got %q", payload.Item.TemplateCode)
	}

	if payload.ProvisionJob.SiteID == "" {
		t.Fatal("expected provision job site id to be populated")
	}

	if payload.ProvisionJob.Status != "pending" {
		t.Fatalf("expected pending provision job, got %q", payload.ProvisionJob.Status)
	}
}

func TestCreateSiteRequiresActiveSubscription(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	body := []byte(`{"name":"Kedai Nur","slug":"kedai-nur","template_code":"marketing","plan_code":"creator","subscription_id":"sub_missing"}`)
	req := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/sites", bytes.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusNotFound {
		t.Fatalf("expected 404, got %d: %s", res.Code, res.Body.String())
	}
}

func TestStripeWebhook(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	body := []byte(`{"id":"evt_123","type":"checkout.session.completed"}`)
	req := httptest.NewRequest(stdhttp.MethodPost, "/webhooks/stripe", bytes.NewReader(body))
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusAccepted {
		t.Fatalf("expected 202, got %d: %s", res.Code, res.Body.String())
	}

	var payload struct {
		Item struct {
			ID     string `json:"id"`
			Type   string `json:"type"`
			Status string `json:"status"`
		} `json:"item"`
	}
	if err := json.Unmarshal(res.Body.Bytes(), &payload); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}

	if payload.Item.ID != "evt_123" || payload.Item.Status != "accepted" {
		t.Fatalf("unexpected webhook payload: %+v", payload.Item)
	}
}

func TestStripeWebhookRejectsInvalidSignatureInStrictMode(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site", StripeWebhookSecret: "whsec_test"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}
	app.StripeVerifier = stripeinfra.NewVerifier("whsec_test", true)

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site", StripeWebhookSecret: "whsec_test"}, app)
	body := []byte(`{"id":"evt_123","type":"checkout.session.completed"}`)
	req := httptest.NewRequest(stdhttp.MethodPost, "/webhooks/stripe", bytes.NewReader(body))
	req.Header.Set("Stripe-Signature", "invalid")
	res := httptest.NewRecorder()

	handler.ServeHTTP(res, req)

	if res.Code != stdhttp.StatusBadRequest {
		t.Fatalf("expected 400, got %d: %s", res.Code, res.Body.String())
	}
}

func TestAdminJobsAndAuditEvents(t *testing.T) {
	app, err := NewApp(context.Background(), config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"})
	if err != nil {
		t.Fatalf("failed to build app: %v", err)
	}

	_, err = app.Billing.HandleStripeWebhook(context.Background(), []byte(`{
		"id":"evt_seed",
		"type":"customer.subscription.created",
		"data":{"object":{
			"id":"sub_123",
			"customer":"cus_123",
			"status":"active",
			"current_period_start":1710000000,
			"current_period_end":1712592000,
			"cancel_at_period_end":false,
			"metadata":{"plan_code":"creator","user_id":"user_123"},
			"items":{"data":[{"price":{"currency":"myr","unit_amount":4900}}]}
		}}
	}`))
	if err != nil {
		t.Fatalf("failed to seed subscription: %v", err)
	}

	handler := routes(config.Config{AppEnv: "test", HTTPAddr: ":0", BaseDomain: "blytz.site"}, app)
	createBody := []byte(`{"name":"Kedai Nur","slug":"kedai-nur","template_code":"marketing","plan_code":"creator","subscription_id":"sub_123"}`)
	createReq := httptest.NewRequest(stdhttp.MethodPost, "/api/v1/sites", bytes.NewReader(createBody))
	createRes := httptest.NewRecorder()
	handler.ServeHTTP(createRes, createReq)
	if createRes.Code != stdhttp.StatusCreated {
		t.Fatalf("expected 201 from site create, got %d", createRes.Code)
	}

	jobsReq := httptest.NewRequest(stdhttp.MethodGet, "/api/v1/admin/jobs", nil)
	jobsRes := httptest.NewRecorder()
	handler.ServeHTTP(jobsRes, jobsReq)
	if jobsRes.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200 from admin jobs, got %d", jobsRes.Code)
	}

	auditReq := httptest.NewRequest(stdhttp.MethodGet, "/api/v1/admin/audit-events", nil)
	auditRes := httptest.NewRecorder()
	handler.ServeHTTP(auditRes, auditReq)
	if auditRes.Code != stdhttp.StatusOK {
		t.Fatalf("expected 200 from admin audit events, got %d", auditRes.Code)
	}

	var jobsPayload struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(jobsRes.Body.Bytes(), &jobsPayload); err != nil {
		t.Fatalf("failed to decode jobs payload: %v", err)
	}
	if len(jobsPayload.Items) != 1 {
		t.Fatalf("expected 1 job, got %d", len(jobsPayload.Items))
	}

	var auditPayload struct {
		Items []map[string]any `json:"items"`
	}
	if err := json.Unmarshal(auditRes.Body.Bytes(), &auditPayload); err != nil {
		t.Fatalf("failed to decode audit payload: %v", err)
	}
	if len(auditPayload.Items) < 2 {
		t.Fatalf("expected at least 2 audit events, got %d", len(auditPayload.Items))
	}
}
