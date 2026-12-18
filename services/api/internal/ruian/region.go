package ruian

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/terrareality/terrareality/services/api/internal/db"
)

// Whole is the --region value of the whole register (every municipality of
// the Czech Republic).
const Whole = "cz"

// KrajPrefix starts a --region value that names one region (kraj) of the
// imported administrative units by its code, slug or name: "kraj:K27",
// "kraj:stredocesky-kraj", "kraj:Středočeský kraj".
const KrajPrefix = "kraj:"

// Resolve returns the region a --region value names: a built-in launch region
// (Regions), the whole country (no municipality list, everything is kept) or
// one kraj, whose municipalities are read from admin_units. A kraj therefore
// needs the boundaries imported first.
func Resolve(ctx context.Context, q *db.Queries, ref string) (Region, error) {
	if r, ok := Regions[ref]; ok {
		return r, nil
	}
	if ref == Whole {
		return Region{Name: "Česká republika"}, nil
	}
	name, ok := strings.CutPrefix(ref, KrajPrefix)
	name = strings.TrimSpace(name)
	if !ok || name == "" {
		return Region{}, fmt.Errorf("unknown region %q (known: %s)", ref, Known())
	}
	unit, err := q.FindRegionUnit(ctx, name)
	if errors.Is(err, pgx.ErrNoRows) {
		return Region{}, fmt.Errorf("no kraj %q among the administrative units: import the boundaries first (--boundaries), then name it by code, slug or name", name)
	}
	if err != nil {
		return Region{}, err
	}
	rows, err := q.MunicipalitiesOfUnit(ctx, unit.Path)
	if err != nil {
		return Region{}, err
	}
	r := Region{Name: unit.Name, Municipalities: map[int32]string{}}
	for _, m := range rows {
		// The code of a municipality unit is its RÚIAN code; synthetic keys are not municipalities of the register.
		if code, err := strconv.ParseInt(m.Code, 10, 32); err == nil {
			r.Municipalities[int32(code)] = m.Name
		}
	}
	if len(r.Municipalities) == 0 {
		return Region{}, fmt.Errorf("kraj %s has no municipalities among the administrative units", unit.Name)
	}
	return r, nil
}

// Known lists the accepted --region values, for messages.
func Known() string {
	keys := make([]string, 0, len(Regions)+2)
	for k := range Regions {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return strings.Join(append(keys, Whole, KrajPrefix+"<code, slug or name>"), ", ")
}

// Tally is the import filter of a region that also counts the municipalities
// it kept. A region without a municipality list keeps everything.
type Tally struct {
	region Region
	mu     sync.Mutex
	seen   map[int32]bool
}

// NewTally returns the filter of region r.
func NewTally(r Region) *Tally { return &Tally{region: r, seen: map[int32]bool{}} }

// Keep implements the import filter.
func (t *Tally) Keep(code int32) bool {
	if t.region.Municipalities != nil {
		if _, ok := t.region.Municipalities[code]; !ok {
			return false
		}
	}
	t.mu.Lock()
	t.seen[code] = true
	t.mu.Unlock()
	return true
}

// Municipalities is the number of municipalities the import met and kept.
func (t *Tally) Municipalities() int {
	t.mu.Lock()
	defer t.mu.Unlock()
	return len(t.seen)
}

// Missing lists the region's municipalities the import did not meet, sorted
// by name (nothing for the whole country, which has no list).
func (t *Tally) Missing() []string {
	t.mu.Lock()
	defer t.mu.Unlock()
	var out []string
	for code, name := range t.region.Municipalities {
		if !t.seen[code] {
			out = append(out, fmt.Sprintf("%s (%d)", name, code))
		}
	}
	sort.Strings(out)
	return out
}

// Settle makes a bulk import searchable. New rows sit in the pending list of
// the trigram index until a vacuum moves them, and every autocomplete query
// scans that list: after the whole register that is tens of seconds a query.
// Settle empties the list and refreshes the planner statistics; it needs the
// owner of the table.
func Settle(ctx context.Context, pool *pgxpool.Pool) error {
	if _, err := pool.Exec(ctx, "SELECT gin_clean_pending_list('ruian_places_search'::regclass)"); err != nil {
		return err
	}
	_, err := pool.Exec(ctx, "ANALYZE ruian_places")
	return err
}
