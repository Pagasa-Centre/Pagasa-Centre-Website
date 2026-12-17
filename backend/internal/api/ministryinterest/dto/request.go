package dto

type SubmitRequest struct {
	MinistryID string `json:"ministry_id"`
	Name       string `json:"name"`
	Email      string `json:"email"`
	Phone      string `json:"phone,omitempty"`
	Message    string `json:"message,omitempty"`
}