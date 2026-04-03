package domain

const SiteStatusRequested = "requested"

type Site struct {
	ID              string `json:"id"`
	UserID          string `json:"user_id,omitempty"`
	SubscriptionID  string `json:"subscription_id,omitempty"`
	Name            string `json:"name"`
	Slug            string `json:"slug"`
	TemplateCode    string `json:"template_code"`
	TemplateVersion string `json:"template_version"`
	EmDashVersion   string `json:"emdash_version"`
	Status          string `json:"status"`
	SiteURL         string `json:"site_url,omitempty"`
	WorkerName      string `json:"worker_name,omitempty"`
	D1DatabaseID    string `json:"d1_database_id,omitempty"`
	R2BucketName    string `json:"r2_bucket_name,omitempty"`
}

type SiteProvisionUpdate struct {
	SiteID       string
	WorkerName   string
	D1DatabaseID string
	R2BucketName string
}

type CreateSiteInput struct {
	Name           string `json:"name"`
	Slug           string `json:"slug"`
	PlanCode       string `json:"plan_code"`
	SubscriptionID string `json:"subscription_id"`
	Template       string `json:"template_code"`
}
