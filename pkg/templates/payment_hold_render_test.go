package templates_test

import (
	"strings"
	"testing"

	"github.com/prodigy90/email-service-go/internal/domain"
	"github.com/prodigy90/email-service-go/internal/service"
)

// payment_hold_1/2 go to a signup held at the paywall (no trial since
// 2026-12-04) who never opened checkout. They render for a named and an
// unnamed reader, never promise a trial or a code, always carry the plan
// button and the founder chat link, and end the series without a teaser.
func TestPaymentHold_RendersForHeldSignups(t *testing.T) {
	ts := newTestTemplateService(t)
	branding := domain.DefaultBranding()
	chat := "https://www.wasbot.app/wa?text=Hi%20Victor%2C%20I%20have%20a%20question%20before%20I%20pay%20for%20WASBOT."
	named := withKeys(baseLifecycleData(), map[string]interface{}{"ChatURL": chat, "FirstName": "Ada"})
	bare := map[string]interface{}{"Name": "there", "PricingURL": "https://www.wasbot.app/pricing", "ChatURL": chat}
	for _, name := range []string{"payment_hold_1", "payment_hold_2"} {
		for label, data := range map[string]map[string]interface{}{"named": named, "bare": bare} {
			l := name + " [" + label + "]"
			subject, body, html, err := ts.RenderWithBranding(name, data, branding)
			if err != nil {
				t.Fatalf("%s: render failed: %v", l, err)
			}
			assertClean(t, l, subject, body, html)
			for part, out := range map[string]string{"subject": subject, "body": body, "html": html} {
				low := strings.ToLower(out)
				for _, banned := range []string{"trial", "free", "discount", "code ", "tomorrow:"} {
					if strings.Contains(low, banned) {
						t.Errorf("%s %s: says %q to a held signup", l, part, banned)
					}
				}
			}
			if !strings.Contains(body, "https://www.wasbot.app/pricing") || !strings.Contains(html, `href="https://www.wasbot.app/pricing"`) {
				t.Errorf("%s: no plan link", l)
			}
			if !strings.Contains(body, chat) || !strings.Contains(html, chat) {
				t.Errorf("%s: missing the founder chat link", l)
			}
			if n := countSignoffs(body, html); n != [2]int{1, 1} {
				t.Errorf("%s: sign-offs (body, html) = %v, want one each", l, n)
			}
		}
	}
}

// The first nudge is a purchase reminder an hour after signup, like
// checkout_abandoned, so the daily marketing cap never holds it; the second
// is ordinary series mail.
func TestPaymentHold_CapClassification(t *testing.T) {
	if !service.IsServiceTemplate("payment_hold_1") {
		t.Error("payment_hold_1 must be cap-exempt service mail")
	}
	if service.IsServiceTemplate("payment_hold_2") {
		t.Error("payment_hold_2 must count as marketing")
	}
}
