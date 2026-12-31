package app

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"

	"github.com/terrareality/terrareality/services/api/internal/notify"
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

// A stack without a relay (the first deploy of the NAS profile prod) starts
// and "sends" without an error: the message is only logged, with a masked
// recipient and without its text, so a sign-in link never ends up in the log.
func TestEmailWithoutRelayOnlyLogs(t *testing.T) {
	var buf bytes.Buffer
	log := slog.New(slog.NewJSONHandler(&buf, nil))
	for _, env := range []string{"dev", "staging", "prod"} {
		s, err := Email(config.Config{Env: env, MailFrom: "no-reply@pilot.example.test"}, log)
		if err != nil {
			t.Fatalf("%s without SMTP_ADDR: %v", env, err)
		}
		if _, ok := s.(notify.Log); !ok {
			t.Fatalf("%s without SMTP_ADDR: sender %T, want the log sender", env, s)
		}
		err = s.Send(context.Background(), notify.Message{Channel: notify.Email, To: "jan.novak@example.test",
			Template: "magic_link", Subject: "Sign in", Text: "https://app.example.test/auth/verify?token=one-time-token"})
		if err != nil {
			t.Fatalf("%s: send without a relay: %v", env, err)
		}
	}
	out := buf.String()
	if strings.Count(out, "not delivered") != 3 || !strings.Contains(out, "magic_link") {
		t.Errorf("log does not report the undelivered messages: %s", out)
	}
	if strings.Contains(out, "one-time-token") || strings.Contains(out, "jan.novak") {
		t.Errorf("log holds the link or the full address: %s", out)
	}

	s, err := Email(config.Config{Env: "staging", SMTPAddr: "smtp.example.test:587"}, log)
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := s.(*notify.SMTP); !ok {
		t.Fatalf("with SMTP_ADDR: sender %T, want the relay", s)
	}
	if s, err = Email(config.Config{Env: "staging", SMTPAddr: "smtp.example.test"}, log); err == nil || s != nil {
		t.Fatalf("SMTP_ADDR without a port: sender %v, err %v", s, err)
	}
}
