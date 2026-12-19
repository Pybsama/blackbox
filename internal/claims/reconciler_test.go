package claims

import (
	"slices"
	"testing"
)

func TestReconcileFileLocations(t *testing.T) {
	const file = "internal/diff/policy.go"
	for _, mention := range []string{
		"policy.go:42",
		"policy.go:42:8",
		"`internal/diff/policy.go:42-58`",
		"(./internal/diff/policy.go:10:4-25:8),",
		"policy.go#L10",
		"internal\\diff\\policy.go#L10-L25.",
	} {
		got := Reconcile(Input{Summary: "Updated " + mention, Changed: []string{file}})
		if !slices.Equal(got.Verified, []string{file}) || len(got.Unreported) != 0 {
			t.Errorf("mention %q: %+v", mention, got)
		}
	}
}

func TestReconcileIgnoresURLsAndIncompleteRanges(t *testing.T) {
	got := Reconcile(Input{
		Summary: "https://example.org/main/policy.go#L1-L5 policy.go:2- policy.go#L1-L other.go:5-9",
		Changed: []string{"policy.go"},
	})
	if !slices.Equal(got.Unreported, []string{"policy.go"}) || !slices.Equal(got.Phantom, []string{"other.go"}) {
		t.Fatalf("unexpected reconciliation: %+v", got)
	}
}
