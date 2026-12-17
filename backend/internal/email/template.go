package email

import (
	"bytes"
	"fmt"
	"html/template"
	"strings"

	"pagasacentre/backend/internal/notify"
)

// Key dates from the leaders' meeting (24 May 2026). Hardcoded for v1 — admins
// don't need to edit these mid-campaign. If we run another camp in a future
// year these should move to the camp_config table.
const (
	KeyDatesRegistration  = "15 - 30 June"
	KeyDatesAllocation    = "1 - 15 July"
	KeyDatesFinalPayment  = "16 - 31 July"
	AllocationContactName = "Bro Ash"
)

type templateData struct {
	ToName               string
	AmountFormatted      string // "£100.00" when AmountPence > 0, empty otherwise
	CamperCount          int
	HasMinor             bool
	ConsentFormURL       string
	IsDepositConfirm     bool // true when AmountPence > 0 and not PaidInFull
	IsFree               bool // church-sponsored registration
	IsPaidInFull         bool // paid entire camp cost at registration
	KeyDatesRegistration string
	KeyDatesAllocation   string
	KeyDatesFinalPayment string
	BroAsh               string
}

// renderDepositConfirmation builds the (subject, htmlBody) for a deposit /
// day-pass confirmation email.
func renderDepositConfirmation(p notify.DepositConfirmation) (subject, htmlBody string, err error) {
	td := templateData{
		ToName:               p.ToName,
		CamperCount:          p.CamperCount,
		HasMinor:             p.HasMinor,
		ConsentFormURL:       p.ConsentFormURL,
		IsDepositConfirm:     p.AmountPence > 0 && !p.PaidInFull,
		IsFree:               p.IsFree,
		IsPaidInFull:         p.PaidInFull,
		KeyDatesRegistration: KeyDatesRegistration,
		KeyDatesAllocation:   KeyDatesAllocation,
		KeyDatesFinalPayment: KeyDatesFinalPayment,
		BroAsh:               AllocationContactName,
	}
	if p.PaidInFull {
		td.AmountFormatted = formatPence(p.AmountPence, p.Currency)
		subject = "Your PC Summer Camp 2026 payment has been received"
	} else if td.IsDepositConfirm {
		td.AmountFormatted = formatPence(p.AmountPence, p.Currency)
		subject = "Your PC Summer Camp 2026 deposit has been received"
	} else {
		subject = "Your PC Summer Camp 2026 registration is confirmed"
	}

	tmpl, err := template.New("deposit").Parse(depositConfirmationHTML)
	if err != nil {
		return "", "", fmt.Errorf("parse template: %w", err)
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, td); err != nil {
		return "", "", fmt.Errorf("execute template: %w", err)
	}
	return subject, buf.String(), nil
}

// formatPence renders an integer pence amount as e.g. "£100.00".
func formatPence(pence int, currency string) string {
	if currency == "" {
		currency = "GBP"
	}
	symbol := "£"
	if currency != "GBP" {
		symbol = currency + " "
	}
	return fmt.Sprintf("%s%d.%02d", symbol, pence/100, pence%100)
}

func renderAllocationReleased(p notify.AllocationReleased) (subject, htmlBody string, err error) {
	subject = "PC Summer Camp 2026 — accommodation allocation released"
	names := ""
	for _, n := range p.CamperNames {
		names += "<li>" + template.HTMLEscapeString(n) + "</li>"
	}
	if p.Cancelled {
		htmlBody = fmt.Sprintf(`<!DOCTYPE html><html><body style="font-family:sans-serif;color:#333">
<p>Dear %s,</p>
<p>Your accommodation allocation for PC Summer Camp 2026 has been released by the White Team for one of the following reasons:</p>
<ol>
  <li>You chose a different accommodation option from the one originally assigned to you.</li>
  <li>There was a minor error in your invoice.</li>
</ol>
<ul>%s</ul>
<p>A revised invoice will be issued to you shortly.</p>
<p>Thank you for your patience and understanding!</p>
<p>God bless,<br>Pag-Asa Centre</p>
</body></html>`, template.HTMLEscapeString(p.ToName), names)
		return subject, htmlBody, nil
	}
	reason := template.HTMLEscapeString(p.Reason)
	htmlBody = fmt.Sprintf(`<!DOCTYPE html><html><body style="font-family:sans-serif;color:#333">
<p>Dear %s,</p>
<p>Your temporary accommodation allocation for PC Summer Camp 2026 has been released because the balance invoice was not paid by the due date.</p>
<p><strong>Reason:</strong> %s</p>
<ul>%s</ul>
<p>If you still wish to attend, please speak to your cell leader or the White Team. You may register again if places are still available.</p>
<p>God bless,<br>Pag-Asa Centre</p>
</body></html>`, template.HTMLEscapeString(p.ToName), reason, names)
	return subject, htmlBody, nil
}

// renderAccommodationChangeCallout returns a highlighted warning block when the
// family was placed outside their accommodation preferences. Used inline in
// emails we control (invoice fallback, balance-paid, sponsorship confirmed).
func renderAccommodationChangeCallout(changes []notify.AccommodationChange) string {
	if len(changes) == 0 {
		return ""
	}
	lines := ""
	for _, ch := range changes {
		prefs := ""
		if ch.FirstChoice != "" && ch.SecondChoice != "" {
			prefs = template.HTMLEscapeString(ch.FirstChoice) + " (1st) / " +
				template.HTMLEscapeString(ch.SecondChoice) + " (2nd)"
		} else if ch.FirstChoice != "" {
			prefs = template.HTMLEscapeString(ch.FirstChoice) + " (1st choice)"
		} else if ch.SecondChoice != "" {
			prefs = template.HTMLEscapeString(ch.SecondChoice) + " (2nd choice)"
		}
		line := "<li><strong>" + template.HTMLEscapeString(ch.CamperName) + "</strong>"
		if prefs != "" {
			line += " — asked for " + prefs
		}
		line += " — placed in <strong>" + template.HTMLEscapeString(ch.Allocated) + "</strong>"
		if ch.TentGuidance {
			line += " (bring your own tent)"
		}
		line += "</li>"
		lines += line
	}
	return `<div style="margin:0 0 20px; padding:16px; background:#fef3c7; border:1px solid #f59e0b; border-radius:8px;">
  <p style="margin:0 0 8px; font-weight:bold; color:#92400e;">Important — your accommodation is different from what you requested</p>
  <p style="margin:0 0 8px; font-size:14px; color:#78350f;">We couldn't place everyone in their preferred accommodation. Please read the details below carefully before paying or arriving at camp.</p>
  <ul style="margin:0; padding-left:20px; font-size:14px; color:#78350f;">` + lines + `</ul>
</div>`
}

func renderAccommodationChanged(p notify.AccommodationChangedNotice) (subject, htmlBody string, err error) {
	subject = "Important — your PC Summer Camp 2026 accommodation"
	name := p.ToName
	if name == "" {
		name = "there"
	}
	items := ""
	for _, ch := range p.Items {
		prefs := ""
		if ch.FirstChoice != "" && ch.SecondChoice != "" {
			prefs = template.HTMLEscapeString(ch.FirstChoice) + " (1st) / " +
				template.HTMLEscapeString(ch.SecondChoice) + " (2nd)"
		} else if ch.FirstChoice != "" {
			prefs = template.HTMLEscapeString(ch.FirstChoice) + " (1st choice)"
		} else if ch.SecondChoice != "" {
			prefs = template.HTMLEscapeString(ch.SecondChoice) + " (2nd choice)"
		}
		line := "<li><strong>" + template.HTMLEscapeString(ch.CamperName) + "</strong>"
		if prefs != "" {
			line += " — asked for " + prefs
		}
		line += " — placed in <strong>" + template.HTMLEscapeString(ch.Allocated) + "</strong>"
		if ch.TentGuidance {
			line += " (bring your own tent)"
		}
		line += "</li>"
		items += line
	}
	paymentNote := ""
	if p.AwaitingPayment {
		paymentNote = `<p style="margin:16px 0 0; padding:12px; background:#fff7ed; border:1px solid #fdba74; border-radius:8px; font-size:14px; color:#9a3412;">
  <strong>Before you pay:</strong> you will receive a separate balance invoice from Stripe. The amount reflects the accommodation listed above — not necessarily what you originally chose. Please check carefully before paying.
</p>`
	}
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your accommodation is different from what you requested</h1>
  <p>Hi %s,</p>
  <p>We're sorry — we couldn't place everyone in their preferred accommodation for <strong>PC Summer Camp 2026</strong>. Your family has been allocated as follows:</p>
  <ul style="padding-left:20px;">%s</ul>
  %s
  <p>If this won't work for you, please contact a member of the white team or speak to your cell leader as soon as possible.</p>
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		template.HTMLEscapeString(name),
		items,
		paymentNote,
	)
	return subject, htmlBody, nil
}

func renderBalanceInvoice(p notify.BalanceInvoice) (subject, htmlBody string, err error) {
	subject = "Your PC Summer Camp 2026 balance is ready to pay"
	names := ""
	for _, n := range itemLines(p.Items) {
		names += "<li>" + template.HTMLEscapeString(n) + "</li>"
	}
	due := ""
	if d := formatDate(p.DueAt); d != "" {
		due = fmt.Sprintf(
			`<p>Please pay by <strong>%s</strong>. If the balance is unpaid by then, the accommodation may be released.</p>`,
			template.HTMLEscapeString(d))
	}
	amount := ""
	if lbl := amountLabel(p.Amount); lbl != "" {
		amount = fmt.Sprintf(`<p>Amount due: <strong>%s</strong></p>`, template.HTMLEscapeString(lbl))
	}
	camperBlock := ""
	if names != "" {
		camperBlock = "<p>This payment covers:</p><ul>" + names + "</ul>"
	}
	callout := renderAccommodationChangeCallout(p.Changes)
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your camp balance is ready to pay</h1>
  %s
  <p>Hi %s,</p>
  <p>Your accommodation for <strong>PC Summer Camp 2026</strong> has been allocated. Please pay your remaining balance to confirm your place.</p>
  %s
  %s
  <p style="margin:24px 0;">
    <a href="%s" style="display:inline-block; background:#3ea463; color:#fff; padding:12px 22px; text-decoration:none; font-weight:bold; border-radius:8px;">Pay your balance</a>
  </p>
  <p style="font-size:13px; color:#666;">Or copy this link into your browser:<br>%s</p>
  %s
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		callout,
		template.HTMLEscapeString(p.ToName),
		amount,
		due,
		template.HTMLEscapeString(p.PayURL),
		template.HTMLEscapeString(p.PayURL),
		camperBlock,
	)
	return subject, htmlBody, nil
}

func renderCoachInvoice(p notify.CoachInvoice) (subject, htmlBody string, err error) {
	subject = "Your PC Summer Camp 2026 coach fee is ready to pay"
	due := ""
	if d := formatDate(p.DueAt); d != "" {
		due = fmt.Sprintf(
			`<p>Please pay by <strong>%s</strong>.</p>`,
			template.HTMLEscapeString(d))
	}
	amount := ""
	if lbl := amountLabel(p.Amount); lbl != "" {
		amount = fmt.Sprintf(`<p>Amount due: <strong>%s</strong></p>`, template.HTMLEscapeString(lbl))
	}
	passengers := "passenger"
	if p.PassengerCount != 1 {
		passengers = "passengers"
	}
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your camp coach fee is ready to pay</h1>
  <p>Hi %s,</p>
  <p>You opted for a spot on the coach to <strong>PC Summer Camp 2026</strong>. This covers %d coach %s. Please pay to confirm your seat(s).</p>
  %s
  %s
  <p style="margin:24px 0;">
    <a href="%s" style="display:inline-block; background:#3ea463; color:#fff; padding:12px 22px; text-decoration:none; font-weight:bold; border-radius:8px;">Pay your coach fee</a>
  </p>
  <p style="font-size:13px; color:#666;">Or copy this link into your browser:<br>%s</p>
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		template.HTMLEscapeString(p.ToName),
		p.PassengerCount,
		passengers,
		amount,
		due,
		template.HTMLEscapeString(p.PayURL),
		template.HTMLEscapeString(p.PayURL),
	)
	return subject, htmlBody, nil
}

func renderBalancePaid(p notify.BalancePaid) (subject, htmlBody string, err error) {
	name := p.ContactName
	if name == "" {
		name = p.ContactEmail
	}
	subject = "Camp balance paid — " + name
	items := ""
	for _, it := range itemLines(p.Items) {
		items += "<li>" + template.HTMLEscapeString(it) + "</li>"
	}
	itemsBlock := ""
	if items != "" {
		itemsBlock = "<p style=\"margin:0 0 4px;\"><strong>People covered:</strong></p><ul style=\"margin:0 0 16px;\">" + items + "</ul>"
	}
	amount := ""
	if lbl := amountLabel(p.Amount); lbl != "" {
		amount = fmt.Sprintf(`<tr><td style="padding:2px 12px 2px 0;color:#555;">Amount paid</td><td style="padding:2px 0;font-weight:bold;">%s</td></tr>`,
			template.HTMLEscapeString(lbl))
	}
	paidDate := ""
	if d := formatDate(&p.PaidAt); d != "" {
		paidDate = fmt.Sprintf(`<tr><td style="padding:2px 12px 2px 0;color:#555;">Paid on</td><td style="padding:2px 0;">%s</td></tr>`,
			template.HTMLEscapeString(d))
	}
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:20px; margin:0 0 16px;">Balance paid in full ✅</h1>
  <p><strong>%s</strong> has paid their PC Summer Camp 2026 balance.</p>
  <table style="border-collapse:collapse; margin:8px 0 16px; font-size:14px;">
    <tr><td style="padding:2px 12px 2px 0;color:#555;">Paid by</td><td style="padding:2px 0;">%s</td></tr>
    <tr><td style="padding:2px 12px 2px 0;color:#555;">Email</td><td style="padding:2px 0;">%s</td></tr>
    %s
    %s
  </table>
  %s
  <p style="color:#555;font-size:13px;">This is an automatic notification for the White Team.</p>
</body></html>`,
		template.HTMLEscapeString(name),
		template.HTMLEscapeString(name),
		template.HTMLEscapeString(p.ContactEmail),
		amount,
		paidDate,
		itemsBlock,
	)
	return subject, htmlBody, nil
}

func renderBalancePaidConfirmation(p notify.BalancePaidConfirmation) (subject, htmlBody string, err error) {
	subject = "Your PC Summer Camp 2026 place is confirmed"
	name := p.ToName
	if name == "" {
		name = "there"
	}
	items := ""
	for _, it := range itemLines(p.Items) {
		items += "<li>" + template.HTMLEscapeString(it) + "</li>"
	}
	accommodationBlock := ""
	if items != "" {
		accommodationBlock = `<p style="margin:16px 0 4px;"><strong>Your accommodation:</strong></p><ul style="margin:0 0 16px;">` + items + "</ul>"
	}
	amountBlock := ""
	if lbl := amountLabel(p.Amount); lbl != "" {
		amountBlock = fmt.Sprintf(`<p>We've received your balance payment of <strong>%s</strong>.</p>`,
			template.HTMLEscapeString(lbl))
	}
	callout := renderAccommodationChangeCallout(p.Changes)
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your camp place is confirmed ✅</h1>
  %s
  <p>Hi %s,</p>
  %s
  <p>Your balance is paid in full and your accommodation for <strong>PC Summer Camp 2026</strong> is now fully confirmed. There's nothing more to pay.</p>
  %s
  <p>If anything looks wrong, reply to this email or speak to your cell leader.</p>
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		callout,
		template.HTMLEscapeString(name),
		amountBlock,
		accommodationBlock,
	)
	return subject, htmlBody, nil
}

func renderSponsorshipConfirmed(p notify.SponsorshipConfirmed) (subject, htmlBody string, err error) {
	subject = "Your PC Summer Camp 2026 place is confirmed"
	name := p.ToName
	if name == "" {
		name = "there"
	}
	items := ""
	for _, it := range itemLines(p.Items) {
		items += "<li>" + template.HTMLEscapeString(it) + "</li>"
	}
	accommodationBlock := ""
	if items != "" {
		accommodationBlock = `<p style="margin:16px 0 4px;"><strong>Your accommodation:</strong></p><ul style="margin:0 0 16px;">` + items + "</ul>"
	}
	callout := renderAccommodationChangeCallout(p.Changes)
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your camp place is confirmed</h1>
  %s
  <p>Hi %s,</p>
  <p>Good news — your accommodation for <strong>PC Summer Camp 2026</strong> has been allocated and your place is fully confirmed. As your registration is sponsored by the church, there is nothing to pay.</p>
  %s
  <p>If anything looks wrong, reply to this email or speak to your cell leader.</p>
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		callout,
		template.HTMLEscapeString(name),
		accommodationBlock,
	)
	return subject, htmlBody, nil
}

func renderBookingUpdated(p notify.BookingUpdated) (subject, htmlBody string, err error) {
	subject = "Your PC Summer Camp 2026 booking has been updated"
	name := p.ToName
	if name == "" {
		name = "there"
	}
	items := ""
	for _, it := range itemLines(p.Items) {
		items += "<li>" + template.HTMLEscapeString(it) + "</li>"
	}
	rosterBlock := ""
	if items != "" {
		rosterBlock = `<p style="margin:16px 0 4px;"><strong>Who is on your booking now:</strong></p><ul style="margin:0 0 16px;">` + items + "</ul>"
	}

	intro := "The White Team has updated who is on your <strong>PC Summer Camp 2026</strong> booking."
	if p.AddedName != "" {
		intro = fmt.Sprintf(
			"<strong>%s</strong> has been added to your <strong>PC Summer Camp 2026</strong> booking.",
			template.HTMLEscapeString(p.AddedName))
	}

	chargeBlock := ""
	if p.AddedName != "" {
		chargeBlock = `<p>Their place and deposit will be added to your balance invoice, so the amount you owe will go up accordingly.</p>`
	}

	invoiceBlock := ""
	if p.InvoiceCancelled {
		invoiceBlock = `<p style="margin:16px 0; padding:12px 16px; background:#fff7ed; border-left:4px solid #f59e0b;">` +
			`Because this changed what you owe, your previous invoice has been cancelled — please don't try to pay it. ` +
			`A replacement invoice with the correct amount is on its way.</p>`
	}

	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Your booking has been updated</h1>
  <p>Hi %s,</p>
  <p>%s</p>
  %s
  %s
  %s
  <p>Please check the list above is right. If anything looks wrong, reply to this email or speak to your cell leader.</p>
  <p style="margin-top:32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body></html>`,
		template.HTMLEscapeString(name),
		intro,
		rosterBlock,
		chargeBlock,
		invoiceBlock,
	)
	return subject, htmlBody, nil
}

func renderMinistryInterest(p notify.MinistryInterest) (subject, htmlBody string, err error) {
	subject = fmt.Sprintf("New Get Involved interest — %s", p.MinistryName)
	leader := p.ToName
	if leader == "" {
		leader = "there"
	}
	phoneBlock := ""
	if strings.TrimSpace(p.VisitorPhone) != "" {
		phoneBlock = fmt.Sprintf(`<p><strong>Phone:</strong> %s</p>`, template.HTMLEscapeString(p.VisitorPhone))
	}
	messageBlock := ""
	if strings.TrimSpace(p.VisitorMsg) != "" {
		messageBlock = fmt.Sprintf(
			`<p style="margin:16px 0 4px;"><strong>Message:</strong></p><p style="white-space:pre-wrap;">%s</p>`,
			template.HTMLEscapeString(p.VisitorMsg))
	}
	htmlBody = fmt.Sprintf(`<!DOCTYPE html>
<html lang="en"><body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color:#1a1a1a; line-height:1.55; max-width:600px; margin:0 auto; padding:24px;">
  <h1 style="font-size:22px; margin:0 0 16px;">Someone wants to get involved</h1>
  <p>Hi %s,</p>
  <p>A visitor submitted the <strong>%s</strong> Get Involved form on the Pag-Asa Centre website.</p>
  <p><strong>Name:</strong> %s</p>
  <p><strong>Email:</strong> %s</p>
  %s
  %s
  <p style="margin-top:24px;">Reply directly to this email to reach them (Reply-To is set to their address).</p>
  <p style="margin-top:32px;">Pag-Asa Centre website</p>
</body></html>`,
		template.HTMLEscapeString(leader),
		template.HTMLEscapeString(p.MinistryName),
		template.HTMLEscapeString(p.VisitorName),
		template.HTMLEscapeString(p.VisitorEmail),
		phoneBlock,
		messageBlock,
	)
	return subject, htmlBody, nil
}

const depositConfirmationHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8">
  <title>PC Summer Camp 2026</title>
</head>
<body style="font-family: -apple-system, Segoe UI, Helvetica, Arial, sans-serif; color: #1a1a1a; line-height: 1.55; max-width: 600px; margin: 0 auto; padding: 24px;">
  <h1 style="font-size: 22px; margin: 0 0 16px;">{{if .IsPaidInFull}}Your payment has been received{{else if .IsDepositConfirm}}Your deposit has been received{{else}}Your registration is confirmed{{end}}</h1>

  <p>Hi {{if .ToName}}{{.ToName}}{{else}}there{{end}},</p>

  {{if .IsPaidInFull}}
  <p>Thank you for registering for <strong>PC Summer Camp 2026</strong>. We've received your payment of <strong>{{.AmountFormatted}}</strong> covering the full cost of camp for {{.CamperCount}} camper{{if ne .CamperCount 1}}s{{end}}. A separate payment receipt has been emailed to you by Stripe.</p>
  {{else if .IsDepositConfirm}}
  <p>Thank you for registering for <strong>PC Summer Camp 2026</strong>. We've received your non-refundable deposit of <strong>{{.AmountFormatted}}</strong> covering {{.CamperCount}} camper{{if ne .CamperCount 1}}s{{end}}. A separate payment receipt has been emailed to you by Stripe.</p>
  {{else if .IsFree}}
  <p>Thank you for registering {{.CamperCount}} camper{{if ne .CamperCount 1}}s{{end}} for <strong>PC Summer Camp 2026</strong>. Your registration is fully sponsored by the church — there is nothing to pay.</p>
  {{else}}
  <p>Thank you for registering {{.CamperCount}} camper{{if ne .CamperCount 1}}s{{end}} for <strong>PC Summer Camp 2026</strong>. Day-pass attendance is charged at £40 per day. The White Team will email you an invoice to pay online — there's nothing to pay right now.</p>
  {{end}}

  <h2 style="font-size: 16px; margin: 24px 0 8px;">What happens next</h2>
  <ol style="padding-left: 20px;">
    <li><strong>{{.KeyDatesRegistration}}</strong> — Registration is open.</li>
    <li><strong>{{.KeyDatesAllocation}}</strong> — The committee allocates rooms. You'll hear from your cell leader, by email, in person, or at arrival on the day.</li>
    {{if .IsPaidInFull}}
    <li><strong>Nothing further to pay</strong> — The White Team will confirm your accommodation after allocation.</li>
    {{else}}
    <li><strong>{{.KeyDatesFinalPayment}}</strong> — Final payment window. Once the balance is settled, your accommodation is fully confirmed.</li>
    {{end}}
  </ol>

  {{if .HasMinor}}
  <h2 style="font-size: 16px; margin: 24px 0 8px;">Parental consent form</h2>
  <p>One or more of the campers on your registration is under 18. Please <strong>print and sign</strong> the parental consent form and hand it to {{.BroAsh}} before the start of camp. We don't accept email scans.</p>
  {{if .ConsentFormURL}}
  <p><a href="{{.ConsentFormURL}}" style="display: inline-block; background: #006848; color: #fff; padding: 10px 18px; text-decoration: none; font-weight: bold;">Download Parental Consent Form</a></p>
  {{end}}
  {{end}}

  <h2 style="font-size: 16px; margin: 24px 0 8px;">Questions?</h2>
  <p>If anything looks wrong, reply to this email or speak to your cell leader.</p>

  <p style="margin-top: 32px;">God bless,<br>The PC Summer Camp 2026 team</p>
</body>
</html>`
