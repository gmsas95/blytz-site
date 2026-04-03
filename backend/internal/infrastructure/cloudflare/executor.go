package cloudflare

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/blytz-site/control-plane/internal/application"
	"github.com/blytz-site/control-plane/internal/domain"
)

var (
	ErrCloudflareNotConfigured    = errors.New("cloudflare api is not configured")
	ErrProvisioningNotImplemented = errors.New("remaining provisioning steps are not implemented")
)

type API interface {
	UpsertWorker(ctx context.Context, name string, script string) error
	CreateD1Database(ctx context.Context, name string) (string, error)
	CreateR2Bucket(ctx context.Context, name string) error
	CreateWorkerRoute(ctx context.Context, pattern string, scriptName string) error
}

type Client struct {
	baseURL   string
	token     string
	accountID string
	zoneID    string
	http      *http.Client
}

func NewClient(baseURL, token, accountID, zoneID string, httpClient *http.Client) Client {
	if httpClient == nil {
		httpClient = http.DefaultClient
	}
	return Client{baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"), token: strings.TrimSpace(token), accountID: strings.TrimSpace(accountID), zoneID: strings.TrimSpace(zoneID), http: httpClient}
}

func (c Client) Configured() bool {
	return c.baseURL != "" && c.token != "" && c.accountID != "" && c.zoneID != ""
}

func (c Client) UpsertWorker(ctx context.Context, name string, script string) error {
	endpoint, err := c.endpoint("accounts", c.accountID, "workers", "scripts", name)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, endpoint, bytes.NewBufferString(script))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/javascript")
	return c.do(req)
}

func (c Client) CreateD1Database(ctx context.Context, name string) (string, error) {
	endpoint, err := c.endpoint("accounts", c.accountID, "d1", "database")
	if err != nil {
		return "", err
	}
	body, _ := json.Marshal(map[string]string{"name": name})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return "", err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")

	var result struct {
		Result struct {
			UUID string `json:"uuid"`
		} `json:"result"`
	}
	if err := c.doJSON(req, &result); err != nil {
		return "", err
	}
	return result.Result.UUID, nil
}

func (c Client) CreateR2Bucket(ctx context.Context, name string) error {
	endpoint, err := c.endpoint("accounts", c.accountID, "r2", "buckets")
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"name": name})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c Client) CreateWorkerRoute(ctx context.Context, pattern string, scriptName string) error {
	endpoint, err := c.endpoint("zones", c.zoneID, "workers", "routes")
	if err != nil {
		return err
	}
	body, _ := json.Marshal(map[string]string{"pattern": pattern, "script": scriptName})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("Content-Type", "application/json")
	return c.do(req)
}

func (c Client) endpoint(parts ...string) (string, error) {
	if !c.Configured() {
		return "", ErrCloudflareNotConfigured
	}
	base, err := url.Parse(c.baseURL)
	if err != nil {
		return "", err
	}
	joined := append([]string{base.Path}, parts...)
	base.Path = path.Join(joined...)
	return base.String(), nil
}

func (c Client) do(req *http.Request) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cloudflare api error: %s", strings.TrimSpace(string(body)))
	}
	return nil
}

func (c Client) doJSON(req *http.Request, target any) error {
	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("cloudflare api error: %s", strings.TrimSpace(string(body)))
	}
	return json.NewDecoder(resp.Body).Decode(target)
}

type Executor struct {
	api    API
	namer  ResourceNamer
	domain string
}

func NewExecutor(api API, baseDomain string) Executor {
	return Executor{api: api, namer: NewResourceNamer("blytz"), domain: strings.TrimSpace(baseDomain)}
}

func (e Executor) Execute(ctx context.Context, job domain.ProvisionJob) (application.ProvisionExecutionResult, error) {
	if e.api == nil {
		return application.ProvisionExecutionResult{Steps: []domain.ProvisionJobStep{newStep(job.ID, domain.ProvisionStepCreateWorker, domain.ProvisionStepStatusFailed, map[string]string{}, ErrCloudflareNotConfigured.Error())}}, ErrCloudflareNotConfigured
	}

	payload := struct {
		SiteID       string `json:"site_id"`
		TemplateCode string `json:"template_code"`
		SiteURL      string `json:"site_url"`
	}{SiteID: job.SiteID, TemplateCode: "unknown"}
	_ = json.Unmarshal([]byte(job.PayloadJSON), &payload)

	workerName := e.namer.WorkerName(payload.SiteID)
	d1Name := e.namer.D1Name(payload.SiteID)
	r2Name := e.namer.R2BucketName(payload.SiteID)
	routePattern := e.routePattern(payload.SiteURL)

	result := application.ProvisionExecutionResult{Steps: make([]domain.ProvisionJobStep, 0, 6), SiteUpdate: domain.SiteProvisionUpdate{SiteID: payload.SiteID}}

	if err := e.api.UpsertWorker(ctx, workerName, placeholderWorkerScript()); err != nil {
		result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateWorker, domain.ProvisionStepStatusFailed, map[string]string{"worker_name": workerName}, err.Error()))
		return result, err
	}
	result.SiteUpdate.WorkerName = workerName
	result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateWorker, domain.ProvisionStepStatusSucceeded, map[string]string{"worker_name": workerName}, ""))

	d1ID, err := e.api.CreateD1Database(ctx, d1Name)
	if err != nil {
		result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateD1, domain.ProvisionStepStatusFailed, map[string]string{"d1_name": d1Name}, err.Error()))
		return result, err
	}
	result.SiteUpdate.D1DatabaseID = d1ID
	result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateD1, domain.ProvisionStepStatusSucceeded, map[string]string{"d1_name": d1Name, "d1_database_id": d1ID}, ""))

	if err := e.api.CreateR2Bucket(ctx, r2Name); err != nil {
		result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateR2, domain.ProvisionStepStatusFailed, map[string]string{"r2_bucket_name": r2Name}, err.Error()))
		return result, err
	}
	result.SiteUpdate.R2BucketName = r2Name
	result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepCreateR2, domain.ProvisionStepStatusSucceeded, map[string]string{"r2_bucket_name": r2Name}, ""))

	result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepBindResources, domain.ProvisionStepStatusSucceeded, map[string]string{"worker_name": workerName, "d1_database_id": d1ID, "r2_bucket_name": r2Name}, ""))
	result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepDeployEmDash, domain.ProvisionStepStatusFailed, map[string]string{"template_code": payload.TemplateCode, "site_url": payload.SiteURL}, ErrProvisioningNotImplemented.Error()))

	if routePattern != "" {
		if err := e.api.CreateWorkerRoute(ctx, routePattern, workerName); err != nil {
			result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepAttachRoute, domain.ProvisionStepStatusFailed, map[string]string{"pattern": routePattern, "worker_name": workerName}, err.Error()))
			return result, err
		}
		result.Steps = append(result.Steps, newStep(job.ID, domain.ProvisionStepAttachRoute, domain.ProvisionStepStatusSucceeded, map[string]string{"pattern": routePattern, "worker_name": workerName}, ""))
	}

	return result, ErrProvisioningNotImplemented
}

type ResourceNamer struct{ prefix string }

func NewResourceNamer(prefix string) ResourceNamer {
	clean := strings.Trim(strings.ToLower(prefix), "-")
	if clean == "" {
		clean = "blytz"
	}
	return ResourceNamer{prefix: clean}
}

var nonAlphaNum = regexp.MustCompile(`[^a-z0-9]+`)

func (n ResourceNamer) WorkerName(siteID string) string   { return n.named("worker", siteID) }
func (n ResourceNamer) D1Name(siteID string) string       { return n.named("d1", siteID) }
func (n ResourceNamer) R2BucketName(siteID string) string { return n.named("r2", siteID) }

func (n ResourceNamer) named(kind string, siteID string) string {
	cleanID := strings.Trim(nonAlphaNum.ReplaceAllString(strings.ToLower(siteID), "-"), "-")
	if len(cleanID) > 24 {
		cleanID = cleanID[:24]
	}
	return fmt.Sprintf("%s-%s-%s", n.prefix, kind, cleanID)
}

func (e Executor) routePattern(siteURL string) string {
	if strings.TrimSpace(siteURL) == "" {
		return ""
	}
	parsed, err := url.Parse(siteURL)
	if err != nil || parsed.Host == "" {
		return ""
	}
	return parsed.Host + "/*"
}

func placeholderWorkerScript() string {
	return `export default { async fetch() { return new Response("Blytz provisioning placeholder", { status: 200 }) } }`
}

func newStep(jobID string, stepName string, status string, metadata map[string]string, errMessage string) domain.ProvisionJobStep {
	metadataJSON, _ := json.Marshal(metadata)
	return domain.ProvisionJobStep{ID: generateStepID(jobID, stepName, status), JobID: jobID, StepName: stepName, Status: status, MetadataJSON: string(metadataJSON), ErrorMessage: errMessage}
}

func generateStepID(jobID string, stepName string, status string) string {
	return strings.ReplaceAll(fmt.Sprintf("%s-%s-%s", jobID, stepName, status), ":", "-")
}
