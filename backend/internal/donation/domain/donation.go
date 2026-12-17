package domain

const (
	StatusPending = "pending"
	StatusPaid    = "paid"
	StatusExpired = "expired"
)

type Donation struct {
	ID              string
	AmountPence     int
	Currency        string
	Email           string
	Message         string
	GiftAid         bool
	DonorName       string
	AddressLine1    string
	AddressCity     string
	AddressPostcode string
	Status          string
}

type CheckoutRequest struct {
	AmountPence     int
	Email           string
	Message         string
	GiftAid         bool
	DonorName       string
	AddressLine1    string
	AddressCity     string
	AddressPostcode string
}