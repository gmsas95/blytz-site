package domain

const (
	AuditActorTypeSystem  = "system"
	AuditEntityTypeSite   = "site"
	AuditActionCreateSite = "site.create"
	AuditOutcomeSuccess   = "success"
)

type AuditEvent struct {
	ID           string `json:"id"`
	ActorType    string `json:"actor_type"`
	ActorID      string `json:"actor_id,omitempty"`
	EntityType   string `json:"entity_type"`
	EntityID     string `json:"entity_id"`
	Action       string `json:"action"`
	Outcome      string `json:"outcome"`
	Summary      string `json:"summary"`
	MetadataJSON string `json:"metadata_json"`
}
