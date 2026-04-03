package cloudflare

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/blytz-site/control-plane/internal/domain"
)

func TestResourceNamer(t *testing.T) {
	namer := NewResourceNamer("blytz")
	if got := namer.WorkerName("site_ABC123"); got != "blytz-worker-site-abc123" {
		t.Fatalf("unexpected worker name: %q", got)
	}
	if got := namer.D1Name("site_ABC123"); got != "blytz-d1-site-abc123" {
		t.Fatalf("unexpected d1 name: %q", got)
	}
	if got := namer.R2BucketName("site_ABC123"); got != "blytz-r2-site-abc123" {
		t.Fatalf("unexpected r2 name: %q", got)
	}
}

func TestClientRequestShapes(t *testing.T) {
	var requests []struct {
		Method string
		Path   string
		Body   string
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		requests = append(requests, struct {
			Method string
			Path   string
			Body   string
		}{Method: r.Method, Path: r.URL.Path, Body: string(body)})

		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/client/v4/accounts/account_123/d1/database" {
			_, _ = w.Write([]byte(`{"result":{"uuid":"d1_123"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	client := NewClient(server.URL+"/client/v4", "token_123", "account_123", "zone_123", server.Client())
	if err := client.UpsertWorker(context.Background(), "worker-name", "export default {} "); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	d1ID, err := client.CreateD1Database(context.Background(), "d1-name")
	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if d1ID != "d1_123" {
		t.Fatalf("unexpected d1 id: %q", d1ID)
	}
	if err := client.CreateR2Bucket(context.Background(), "bucket-name"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if err := client.CreateWorkerRoute(context.Background(), "foo.example.com/*", "worker-name"); err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if len(requests) != 4 {
		t.Fatalf("expected 4 requests, got %d", len(requests))
	}
	if requests[0].Method != http.MethodPut || requests[0].Path != "/client/v4/accounts/account_123/workers/scripts/worker-name" {
		t.Fatalf("unexpected worker request: %+v", requests[0])
	}
	if requests[1].Path != "/client/v4/accounts/account_123/d1/database" {
		t.Fatalf("unexpected d1 path: %+v", requests[1])
	}
	if requests[2].Path != "/client/v4/accounts/account_123/r2/buckets" {
		t.Fatalf("unexpected r2 path: %+v", requests[2])
	}
	if requests[3].Path != "/client/v4/zones/zone_123/workers/routes" {
		t.Fatalf("unexpected route path: %+v", requests[3])
	}
}

func TestExecutorReturnsProviderSteps(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Path == "/client/v4/accounts/account_123/d1/database" {
			_, _ = w.Write([]byte(`{"result":{"uuid":"d1_123"}}`))
			return
		}
		_, _ = w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	client := NewClient(server.URL+"/client/v4", "token_123", "account_123", "zone_123", server.Client())
	executor := NewExecutor(client, "blytz.site")
	result, err := executor.Execute(context.Background(), domain.ProvisionJob{
		ID:          "job_1",
		SiteID:      "site_123",
		PayloadJSON: `{"site_id":"site_123","template_code":"marketing","site_url":"https://kedai.blytz.site"}`,
	})
	if err == nil {
		t.Fatal("expected remaining provisioning not implemented error")
	}
	steps := result.Steps
	if len(steps) < 5 {
		t.Fatalf("expected at least 5 steps, got %d", len(steps))
	}
	if steps[0].Status != domain.ProvisionStepStatusSucceeded {
		t.Fatalf("expected first step succeeded, got %q", steps[0].Status)
	}
	if steps[3].StepName != domain.ProvisionStepBindResources || steps[3].Status != domain.ProvisionStepStatusSucceeded {
		t.Fatalf("unexpected bind step: %+v", steps[3])
	}
	if steps[4].StepName != domain.ProvisionStepDeployEmDash || steps[4].Status != domain.ProvisionStepStatusFailed {
		t.Fatalf("unexpected deploy step: %+v", steps[4])
	}
	var metadata map[string]string
	if err := json.Unmarshal([]byte(steps[1].MetadataJSON), &metadata); err != nil {
		t.Fatalf("failed to decode metadata: %v", err)
	}
	if metadata["d1_database_id"] != "d1_123" {
		t.Fatalf("unexpected d1 metadata: %+v", metadata)
	}
	if result.SiteUpdate.WorkerName == "" || result.SiteUpdate.D1DatabaseID != "d1_123" || result.SiteUpdate.R2BucketName == "" {
		t.Fatalf("unexpected site update: %+v", result.SiteUpdate)
	}
}
