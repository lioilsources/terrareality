// Command terractl is the operator CLI.
//
//	terractl staff grant <email>    mark an existing user as platform staff
//	terractl staff revoke <email>   remove staff rights
//	terractl seed-dev               create dev accounts (APP_ENV=dev|test only)
//	terractl ruian import <file>    import RÚIAN address points (CSV or ZIP of CSVs)
//	terractl admin import <file>    import administrative units (GeoJSON, see infra/README-geo.md)
//	terractl seed-search <n>        ensure n synthetic published listings (APP_ENV=dev|test only)
//	terractl reindex                rebuild the search index from approved versions
//	terractl import-ruian --region praha|cz|kraj:<k> [--file f | --url u|official] [--boundaries g.geojson]
//	                                import a launch region's addresses (+ boundaries), offline sample by default
//	terractl onboard-owner --email e --name n [--org o] | --csv f [--dry-run]
//	                                create invited pilot owner organizations (magic-link invitation e-mail)
//	terractl leases import --org <org-id-or-name> --csv <file> [--dry-run]
//	                                import leases signed on paper (one row per tenant, docs/examples/existing-leases.csv)
//	terractl leases cancel-import --org <org-id-or-name> (--lease <id-or-variable-symbol>[,...] | --all) --reason <text> [--dry-run]
//	terractl leases purge-synth --org <org-id-or-name> [--dry-run]
//	                                cancel wrongly imported leases without payments so they can be imported again
//	terractl leases synth [--count 60] [--seed 1] [--cutover YYYY-MM-DD] [--out file]
//	                                write a synthetic existing-leases CSV (invented tenants) for rehearsing an onboarding
//	terractl bank import --org <org-id-or-name> --account <iban-or-connection-id> --csv <file> [--map field=Column,...] [--save-mapping] [--dry-run]
//	                                import a bank statement file (CSV export of the account) and match its transactions
//	terractl bank synth --org <org-id-or-name> [--month YYYY-MM] [--encoding utf-8|windows-1250] [--no-ids] [--out file]
//	                                write a synthetic statement paying the organization's open rent (for rehearsing an onboarding)
//	terractl rotate-secrets [--dry-run] [--batch n]
//	                                re-encrypt sealed columns with the current APP_SECRET_KEY (docs/runbooks/key-rotation.md)
//	terractl demo seed --photos <dir> [--org "TerraReality – ukázka"] [--count 15]
//	                                publish labelled demo listings for the closed beta (any APP_ENV, idempotent)
//	terractl demo list              print the demo listings
//	terractl demo remove            archive all demo listings and delete their photos (docs/runbooks/seed-praha.md)
package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/auth"
	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/platform/config"
	platformdb "github.com/terrareality/terrareality/services/api/internal/platform/db"
	"github.com/terrareality/terrareality/services/api/internal/ruian"
	"github.com/terrareality/terrareality/services/api/internal/search"
)

// Dev accounts created by seed-dev. The password is public on purpose and
// the command refuses to run outside dev/test.
const (
	devStaffEmail = "staff@terra.local"
	devOwnerEmail = "owner@terra.local"
	devPassword   = "terra-dev-password"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "terractl:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) >= 2 && args[0] == "leases" && args[1] == "synth" {
		return synthLeases(args[2:], time.Now(), os.Stdout) // needs no configuration or database
	}
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := platformdb.Open(ctx, cfg.DatabaseURL)
	if err != nil {
		return err
	}
	defer pool.Close()
	q := db.New(pool)
	switch {
	case len(args) >= 1 && args[0] == "import-ruian":
		return importRuian(ctx, cfg, pool, args[1:], os.Stdout)
	case len(args) >= 1 && args[0] == "onboard-owner":
		return onboardOwners(ctx, cfg, pool, args[1:], os.Stdout)
	case len(args) >= 1 && args[0] == "leases":
		return leasesCmd(ctx, pool, args[1:], os.Stdout)
	case len(args) >= 1 && args[0] == "bank":
		return bankCmd(ctx, pool, args[1:], os.Stdout)
	case len(args) >= 1 && args[0] == "demo":
		return demoCmd(ctx, cfg, pool, args[1:], os.Stdout)
	case len(args) >= 1 && args[0] == "rotate-secrets":
		return rotateSecrets(ctx, cfg, pool, args[1:], os.Stdout)
	case len(args) == 3 && args[0] == "staff" && (args[1] == "grant" || args[1] == "revoke"):
		u, err := q.GetUserByEmail(ctx, args[2])
		if err != nil {
			return fmt.Errorf("user %s: %w", args[2], err)
		}
		if err := q.SetStaff(ctx, db.SetStaffParams{ID: u.ID, IsStaff: args[1] == "grant"}); err != nil {
			return err
		}
		fmt.Printf("%s staff=%v\n", u.Email, args[1] == "grant")
		return nil
	case len(args) == 3 && args[0] == "ruian" && args[1] == "import":
		if err := platformdb.Migrate(ctx, pool); err != nil {
			return err
		}
		n, err := ruian.ImportFile(ctx, pool, args[2])
		fmt.Printf("imported %d address points\n", n)
		return err
	case len(args) == 3 && args[0] == "admin" && args[1] == "import":
		if err := platformdb.Migrate(ctx, pool); err != nil {
			return err
		}
		f, err := os.Open(args[2])
		if err != nil {
			return err
		}
		defer f.Close()
		n, err := search.ImportGeoJSON(ctx, pool, f)
		fmt.Printf("imported %d administrative units\n", n)
		return err
	case len(args) == 2 && args[0] == "seed-search":
		if cfg.Env != "dev" && cfg.Env != "test" {
			return errors.New("seed-search only runs with APP_ENV=dev or test")
		}
		var count int
		if _, err := fmt.Sscan(args[1], &count); err != nil {
			return err
		}
		if _, err := ruian.SeedSample(ctx, pool); err != nil {
			return err
		}
		if _, err := search.SeedFromRuian(ctx, pool); err != nil {
			return err
		}
		n, err := search.Synthetic(ctx, pool, count)
		fmt.Printf("added %d synthetic listings\n", n)
		return err
	case len(args) == 1 && args[0] == "reindex":
		ids, err := q.PublishedListingIDs(ctx)
		if err != nil {
			return err
		}
		n := 0
		for _, id := range ids {
			if err := (search.Indexer{}).Index(ctx, q, id); err != nil {
				return fmt.Errorf("listing %s: %w", id, err)
			}
			n++
		}
		if err := q.RefreshListingAggregates(ctx); err != nil {
			return err
		}
		fmt.Printf("reindexed %d listings\n", n)
		return nil
	case len(args) == 1 && args[0] == "seed-dev":
		if cfg.Env != "dev" && cfg.Env != "test" {
			return errors.New("seed-dev only runs with APP_ENV=dev or test")
		}
		if err := platformdb.Migrate(ctx, pool); err != nil {
			return err
		}
		for _, a := range []struct {
			email, name string
			staff       bool
		}{{devStaffEmail, "Terra Staff", true}, {devOwnerEmail, "Olga Majitelová", false}} {
			if err := seedUser(ctx, pool, a.email, a.name, a.staff); err != nil {
				return err
			}
			fmt.Printf("%s / %s (staff=%v)\n", a.email, devPassword, a.staff)
		}
		return nil
	}
	return errors.New("usage: terractl staff grant|revoke <email> | seed-dev | ruian import <file> | admin import <file> | seed-search <n> | reindex | import-ruian --region praha|cz|kraj:<k> [...] | onboard-owner [...] | leases import --org <org> --csv <file> [--dry-run] | leases cancel-import --org <org> (--lease <ref>[,...] | --all) --reason <text> [--dry-run] | leases synth [--count n] [--seed n] [--out file] | bank import --org <org> --account <iban-or-id> --csv <file> [--dry-run] | bank synth --org <org> [--out file] | rotate-secrets [--dry-run] [--batch n] | demo seed --photos <dir> [--org o] [--count n] | demo list | demo remove")
}

func seedUser(ctx context.Context, pool *pgxpool.Pool, email, name string, staff bool) error {
	return pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error {
		q := db.New(tx)
		if _, err := q.GetUserByEmail(ctx, email); err == nil {
			return nil
		}
		hash, err := auth.HashPassword(devPassword)
		if err != nil {
			return err
		}
		now := time.Now()
		u, err := q.CreateUser(ctx, db.CreateUserParams{Email: email, PasswordHash: &hash, DisplayName: name, Locale: "cs", EmailVerifiedAt: &now})
		if err != nil {
			return err
		}
		o, err := q.CreateOrganization(ctx, db.CreateOrganizationParams{Kind: "personal", Name: name, JurisdictionCode: "CZ", PersonalOwnerID: &u.ID})
		if err != nil {
			return err
		}
		if err := q.AddMembership(ctx, db.AddMembershipParams{OrgID: o.ID, UserID: u.ID, Role: "owner"}); err != nil {
			return err
		}
		return q.SetStaff(ctx, db.SetStaffParams{ID: u.ID, IsStaff: staff})
	})
}
