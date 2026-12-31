package ruian

import (
	"strings"
	"testing"
)

func TestTally(t *testing.T) {
	whole := NewTally(Region{Name: "everything"})
	for _, code := range []int32{1, 2, 2, 3} {
		if !whole.Keep(code) {
			t.Fatalf("the whole country dropped %d", code)
		}
	}
	if whole.Municipalities() != 3 || len(whole.Missing()) != 0 {
		t.Fatalf("whole: %d municipalities, missing %v", whole.Municipalities(), whole.Missing())
	}

	part := NewTally(Region{Municipalities: map[int32]string{10: "Beta", 20: "Alfa", 30: "Gama"}})
	if !part.Keep(10) || part.Keep(11) || !part.Keep(10) {
		t.Fatal("a listed region keeps its municipalities only")
	}
	if part.Municipalities() != 1 {
		t.Fatalf("%d municipalities kept", part.Municipalities())
	}
	if got := strings.Join(part.Missing(), "; "); got != "Alfa (20); Gama (30)" {
		t.Fatalf("missing: %s", got)
	}
}

func TestKnown(t *testing.T) {
	for _, want := range []string{"praha", Whole, KrajPrefix} {
		if !strings.Contains(Known(), want) {
			t.Fatalf("%q is not among %s", want, Known())
		}
	}
}
