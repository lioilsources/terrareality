package app

import (
	"testing"

	"github.com/terrareality/terrareality/services/api/internal/platform/config"
)

// Outside dev and test the relay has to encrypt (STARTTLS, or SMTPS on 465),
// and Message-ID carries the sending domain of MAIL_FROM.
func TestMailer(t *testing.T) {
	for _, tc := range []struct {
		env, addr, from   string
		require, implicit bool
		domain            string
	}{
		{"dev", "localhost:1025", "TerraReality <no-reply@terrareality.cz>", false, false, "terrareality.cz"},
		{"test", "localhost:1025", "no-reply@pilot.example.test", false, false, "pilot.example.test"},
		{"staging", "smtp.example.test:587", "TerraReality <no-reply@terrareality.cz>", true, false, "terrareality.cz"},
		{"prod", "smtp.example.test:465", "no-reply@pilot.example.test", false, true, "pilot.example.test"},
		{"staging", "smtp.example.test:25", "not an address", true, false, "terrareality"},
	} {
		m, err := Mailer(config.Config{Env: tc.env, SMTPAddr: tc.addr, MailFrom: tc.from})
		if err != nil {
			t.Fatalf("%s %s: %v", tc.env, tc.addr, err)
		}
		if m.RequireTLS != tc.require || m.ImplicitTLS != tc.implicit || m.IDDomain != tc.domain {
			t.Errorf("%s %s %q: RequireTLS=%v ImplicitTLS=%v IDDomain=%q", tc.env, tc.addr, tc.from, m.RequireTLS, m.ImplicitTLS, m.IDDomain)
		}
		if m.Auth != nil || m.Attempts != 0 {
			t.Errorf("%s %s: Auth=%v Attempts=%d without credentials", tc.env, tc.addr, m.Auth, m.Attempts)
		}
	}
	m, err := Mailer(config.Config{Env: "staging", SMTPAddr: "smtp.example.test:587", SMTPUsername: "relay", SMTPPassword: "x"})
	if err != nil || m.Auth == nil {
		t.Fatalf("with credentials: %v, Auth=%v", err, m.Auth)
	}
	if _, err := Mailer(config.Config{Env: "staging", SMTPAddr: "smtp.example.test"}); err == nil {
		t.Fatal("SMTP_ADDR without a port was accepted")
	}
}
