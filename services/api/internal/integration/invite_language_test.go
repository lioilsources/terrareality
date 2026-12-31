package integration

import (
	"strings"
	"testing"
	"time"

	"github.com/google/uuid"
)

// The invitation of an imported lease's tenant is written in the language
// the landlord chose for it, else in the language of the lease, else in the
// organization's language for tenants (Czech unless changed). The choice
// made with an invitation stays with the lease.
func TestInvitationLanguage(t *testing.T) {
	e := newEnv(t)
	ownerTok, orgID := e.ownerOrg("lang-owner")
	orgPath := "/v1/orgs/" + orgID.String()
	lpath := orgPath + "/leases"
	now := time.Now()
	cutover := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.UTC).Format("2006-01-02")
	type detail struct {
		importedDetail
		TenantLocale string `json:"tenant_locale"`
	}
	imported := func(vs, tenant, email string, more map[string]any) (detail, uuid.UUID) {
		t.Helper()
		body := map[string]any{"template": "byt_doba_neurcita", "starts_on": "2023-05-01", "rent_amount": 1_500_000,
			"due_day": 15, "payee_iban": "CZ65 0800 0000 1920 0014 5399", "payee_name": "Zkušební správa",
			"property_address": "Vzorová 4, Kolín", "variable_symbol": vs, "cutover_on": cutover,
			"parties": []map[string]any{{"name": tenant, "role": "tenant", "email": email}}}
		for k, v := range more {
			body[k] = v
		}
		var d detail
		e.must(201, "POST", lpath+"/import", ownerTok, body, &d)
		for _, p := range d.Parties {
			if p.Role == "tenant" {
				return d, p.ID
			}
		}
		t.Fatalf("no tenant party: %+v", d)
		return d, uuid.Nil
	}
	const czech, english = "pronajímatel Zkušební správa vás zve", "your landlord Zkušební správa invites you"
	invite := func(lease, party uuid.UUID, email string, body map[string]any, want string) detail {
		t.Helper()
		var d detail
		if body == nil { // a nil map would be sent as JSON null, which is not an object
			body = map[string]any{}
		}
		e.must(200, "POST", lpath+"/"+lease.String()+"/parties/"+party.String()+"/invite", ownerTok, body, &d)
		m, ok := e.outbox.Last(email, "lease_invitation")
		if !ok || !strings.Contains(m.Text, want) || !strings.Contains(m.Text, "http://web.test/smlouvy/"+lease.String()) {
			t.Fatalf("invitation %+v, want %q", m, want)
		}
		return d
	}
	setOrg := func(locale string) {
		t.Helper()
		var m struct {
			Organization struct {
				Name         string `json:"name"`
				TenantLocale string `json:"tenant_locale"`
			} `json:"organization"`
		}
		e.must(200, "GET", orgPath, ownerTok, nil, &m)
		e.must(200, "PATCH", orgPath, ownerTok, map[string]any{"name": m.Organization.Name, "tenant_locale": locale}, &m)
		if m.Organization.TenantLocale != locale {
			t.Fatalf("organization language %q, want %q", m.Organization.TenantLocale, locale)
		}
		// Other details are saved without touching the language.
		e.must(200, "PATCH", orgPath, ownerTok, map[string]any{"name": m.Organization.Name}, &m)
		if m.Organization.TenantLocale != locale {
			t.Fatalf("the language changed with the name: %q", m.Organization.TenantLocale)
		}
	}

	// A new organization writes to tenants in Czech.
	annEmail, tomEmail := uniqueEmail("lang-ann"), uniqueEmail("lang-tom")
	a, ann := imported("5501", "Ann Smith", annEmail, nil)
	if a.TenantLocale != "cs" {
		t.Fatalf("language of a new lease: %q", a.TenantLocale)
	}
	invite(a.Lease.ID, ann, annEmail, map[string]any{}, czech)

	// The organization switches to English: its leases without an own language follow.
	setOrg("en")
	if d := invite(a.Lease.ID, ann, annEmail, nil, english); d.TenantLocale != "en" {
		t.Fatalf("the lease does not follow the organization: %q", d.TenantLocale)
	}

	// The landlord picks Czech for this tenant: it stays with the lease.
	if d := invite(a.Lease.ID, ann, annEmail, map[string]any{"locale": "cs"}, czech); d.TenantLocale != "cs" {
		t.Fatalf("the chosen language was not kept: %q", d.TenantLocale)
	}
	invite(a.Lease.ID, ann, annEmail, map[string]any{}, czech)

	// A lease imported with its own language keeps it whatever the organization has.
	setOrg("cs")
	b, tom := imported("5502", "Tom Baker", tomEmail, map[string]any{"tenant_locale": "en"})
	if b.TenantLocale != "en" {
		t.Fatalf("language of the import: %q", b.TenantLocale)
	}
	invite(b.Lease.ID, tom, tomEmail, map[string]any{}, english)

	// Only languages the messages exist in.
	var p problem
	if code := e.call("POST", lpath+"/"+b.Lease.ID.String()+"/parties/"+tom.String()+"/invite", ownerTok,
		map[string]any{"locale": "de"}, &p); code != 400 && code != 422 {
		t.Fatalf("an unknown language: %d %+v", code, p)
	}
	if code := e.call("PATCH", orgPath, ownerTok, map[string]any{"name": "X", "tenant_locale": "de"}, &p); code != 400 && code != 422 {
		t.Fatalf("an unknown organization language: %d %+v", code, p)
	}
}
