package dto

type CheckoutRequest struct {
	AmountPence     int    `json:"amount_pence"`
	Email           string `json:"email"`
	Message         string `json:"message,omitempty"`
	GiftAid         bool   `json:"gift_aid"`
	DonorName       string `json:"donor_name,omitempty"`
	AddressLine1    string `json:"address_line1,omitempty"`
	AddressCity     string `json:"address_city,omitempty"`
	AddressPostcode string `json:"address_postcode,omitempty"`
}