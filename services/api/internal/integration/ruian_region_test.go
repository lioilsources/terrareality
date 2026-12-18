package integration

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/terrareality/terrareality/services/api/internal/db"
	"github.com/terrareality/terrareality/services/api/internal/ruian"
)

// Regions of the address import beyond the launch region: the whole register
// and one kraj taken from the administrative units (the dev seed has Praha,
// Jihomoravský and Moravskoslezský kraj around the sample's three cities).
func TestRuianRegions(t *testing.T) {
	e := newEnv(t)
	ctx := context.Background()
	q := db.New(e.pool)
	const praha, brno = 554782, 582786

	if r, err := ruian.Resolve(ctx, q, "praha"); err != nil || r.Municipalities[praha] != "Praha" || r.Sample == nil {
		t.Fatalf("built-in region: %+v, %v", r.Name, err)
	}

	// The whole country has no list: every row of the file is kept.
	whole, err := ruian.Resolve(ctx, q, ruian.Whole)
	if err != nil || whole.Municipalities != nil {
		t.Fatalf("whole country: %+v, %v", whole, err)
	}
	all := ruian.NewTally(whole)
	total, err := ruian.ImportFiltered(ctx, e.pool, bytes.NewReader(ruian.Sample), all.Keep)
	if err != nil || total == 0 || all.Municipalities() < 3 || len(all.Missing()) != 0 {
		t.Fatalf("whole country: %d rows of %d municipalities, %v", total, all.Municipalities(), err)
	}

	// One kraj by code, slug and name: only its municipalities are kept.
	for _, ref := range []string{"kraj:CZ064", "kraj:jihomoravsky-kraj", "kraj:Jihomoravský kraj", "kraj: jihomoravsky kraj"} {
		r, err := ruian.Resolve(ctx, q, ref)
		if err != nil || r.Name != "Jihomoravský kraj" || r.Municipalities[brno] != "Brno" {
			t.Fatalf("%s: %+v, %v", ref, r, err)
		}
		if _, ok := r.Municipalities[praha]; ok {
			t.Fatalf("%s contains Praha", ref)
		}
		tally := ruian.NewTally(r)
		n, err := ruian.ImportFiltered(ctx, e.pool, bytes.NewReader(ruian.Sample), tally.Keep)
		if err != nil || n == 0 || n >= total || tally.Municipalities() != 1 || len(tally.Missing()) != 0 {
			t.Fatalf("%s: %d of %d rows, %d municipalities, missing %v, %v", ref, n, total, tally.Municipalities(), tally.Missing(), err)
		}
	}

	// The statistics are refreshed after a bulk import (owner of the table).
	if err := ruian.Settle(ctx, e.pool); err != nil {
		t.Fatalf("settle: %v", err)
	}
	if rows, err := q.SearchRuian(ctx, db.SearchRuianParams{Q: "Masarykova 427", Lim: 5}); err != nil || len(rows) == 0 {
		t.Fatalf("autocomplete after the import: %d rows, %v", len(rows), err)
	}

	// The register can be sized after an import.
	if size, err := q.RuianStorage(ctx); err != nil || size.Places < total || size.Municipalities < 3 || size.TableBytes == 0 {
		t.Fatalf("storage: %+v, %v", size, err)
	}

	if _, err := ruian.Resolve(ctx, q, "kraj:nowhere"); err == nil || !strings.Contains(err.Error(), "--boundaries") {
		t.Fatalf("unknown kraj: %v", err)
	}
	for _, ref := range []string{"mars", "", "kraj:"} {
		if _, err := ruian.Resolve(ctx, q, ref); err == nil || !strings.Contains(err.Error(), "known: ") {
			t.Fatalf("region %q: %v", ref, err)
		}
	}
}
