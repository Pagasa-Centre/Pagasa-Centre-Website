package email

import (
	"fmt"
	"net/mail"
)

// Non-camp emails use the display name configured in EMAIL_FROM / SMTP_FROM.
const campSenderName = "PC Summer Camp 2026"

func withDisplayName(from, name string) string {
	a, err := mail.ParseAddress(from)
	if err != nil || a.Address == "" {
		return from
	}
	return fmt.Sprintf("%s <%s>", name, a.Address)
}
