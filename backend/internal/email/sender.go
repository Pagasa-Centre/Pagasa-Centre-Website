package email

import (
	"fmt"
	"net/mail"
)

// Camp emails keep the display name configured in EMAIL_FROM / SMTP_FROM.
const churchSenderName = "Pag-Asa Centre"

func withDisplayName(from, name string) string {
	a, err := mail.ParseAddress(from)
	if err != nil || a.Address == "" {
		return from
	}
	return fmt.Sprintf("%s <%s>", name, a.Address)
}
