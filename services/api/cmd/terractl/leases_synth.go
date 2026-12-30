package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/terrareality/terrareality/services/api/internal/leasing"
)

// synthLeases implements
//
//	terractl leases synth [--count 60] [--seed 1] [--cutover YYYY-MM-DD] [--payee-iban i] [--payee-name n]
//	                      [--first-vs n] [--out file]
//
// It writes a synthetic portfolio of existing leases (leasing.SynthPortfolio:
// invented tenants on the reserved example.test domain, invented streets) in
// the format of `terractl leases import`, for rehearsing the onboarding of a
// property manager (docs/runbooks/pilot-portfolio.md). It reads and writes
// no database; the file goes to --out or to the standard output.
func synthLeases(args []string, now time.Time, out io.Writer) error {
	fs := flag.NewFlagSet("leases synth", flag.ContinueOnError)
	count := fs.Int("count", 60, "number of leases")
	seed := fs.Int64("seed", 1, "seed of the random amounts and start dates (the same seed and day give the same file)")
	cutover := fs.String("cutover", "", "cutover_on of every lease, YYYY-MM-DD (empty: the import default, the first day of next month)")
	iban := fs.String("payee-iban", "", "the landlord's IBAN (default: the documentation account "+leasing.SynthIBAN+")")
	payee := fs.String("payee-name", "", "the account holder (default: "+leasing.SynthPayee+")")
	firstVS := fs.Int64("first-vs", 0, fmt.Sprintf("first own variable symbol (default %d)", int64(leasing.SynthFirstSymbol)))
	path := fs.String("out", "", "write the CSV to this file instead of the standard output")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *count < 1 || *count > 5000 {
		return fmt.Errorf("--count must be 1 to 5000, got %d", *count)
	}
	o := leasing.SynthOptions{Count: *count, Seed: *seed, Today: pragueDay(now), PayeeIBAN: *iban, PayeeName: *payee,
		FirstSymbol: *firstVS}
	if *cutover != "" {
		c, err := time.Parse("2006-01-02", *cutover)
		if err != nil {
			return fmt.Errorf("--cutover: %q is not a date (YYYY-MM-DD)", *cutover)
		}
		o.Cutover = &c
	}
	if *path == "" {
		return leasing.WriteSynthPortfolio(out, o)
	}
	f, err := os.Create(*path)
	if err != nil {
		return err
	}
	if err := leasing.WriteSynthPortfolio(f, o); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	fmt.Fprintf(out, "wrote %d synthetic leases to %s\n", *count, *path)
	return nil
}
