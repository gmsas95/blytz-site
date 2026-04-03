package domain

const (
	ProvisionStepCreateWorker  = "create_worker"
	ProvisionStepCreateD1      = "create_d1"
	ProvisionStepCreateR2      = "create_r2"
	ProvisionStepDeployEmDash  = "deploy_emdash"
	ProvisionStepBindResources = "bind_resources"
	ProvisionStepAttachRoute   = "attach_route"
	ProvisionStepVerifySite    = "verify_site"
	ProvisionStepSendEmail     = "send_email"

	ProvisionStepStatusPlanned   = "planned"
	ProvisionStepStatusRunning   = "running"
	ProvisionStepStatusSucceeded = "succeeded"
	ProvisionStepStatusFailed    = "failed"
)

type ProvisionJobStep struct {
	ID           string `json:"id"`
	JobID        string `json:"job_id"`
	StepName     string `json:"step_name"`
	Status       string `json:"status"`
	MetadataJSON string `json:"metadata_json"`
	ErrorMessage string `json:"error_message,omitempty"`
}
