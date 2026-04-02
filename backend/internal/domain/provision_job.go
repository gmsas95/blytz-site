package domain

const (
	ProvisionJobTypeInitialProvision = "initial_provision"
	ProvisionJobStatusPending        = "pending"
)

type ProvisionJob struct {
	ID             string `json:"id"`
	SiteID         string `json:"site_id"`
	JobType        string `json:"job_type"`
	Status         string `json:"status"`
	AttemptCount   int    `json:"attempt_count"`
	MaxAttempts    int    `json:"max_attempts"`
	IdempotencyKey string `json:"idempotency_key"`
	PayloadJSON    string `json:"payload_json"`
}
