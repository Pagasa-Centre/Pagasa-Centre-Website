package domain

type Leader struct {
	MinistryID string
	Name       string
	Email      string
}

type Lead struct {
	MinistryID string
	Name       string
	Email      string
	Phone      string
	Message    string
}

type SubmitRequest struct {
	MinistryID string
	Name       string
	Email      string
	Phone      string
	Message    string
}

const (
	AttemptStatusSent   = "sent"
	AttemptStatusFailed = "failed"
)

type EmailAttempt struct {
	LeadID  string
	ToEmail string
	Status  string
	Error   string
}