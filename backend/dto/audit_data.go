package dto

type AuditLogData struct {
	AuditID     string    `json:"auditId"`
	UserID      string    `json:"userId,omitempty"`
	UserName    string    `json:"userName,omitempty"`
	UserEmail   string    `json:"userEmail,omitempty"`
	Action      string    `json:"action"`
	EntityType  string    `json:"entityType"`
	EntityID    string    `json:"entityId,omitempty"`
	Description string    `json:"description"`
	CreatedAt   Timestamp `json:"createdAt"`
}

type AuditLogFilter struct {
	Page       int
	Limit      int
	Search     string
	Action     string
	EntityType string
	StartDate  string
	EndDate    string
}
