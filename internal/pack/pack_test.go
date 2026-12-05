package pack

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEstimateTokens(t *testing.T) {
	tests := []struct {
		name string
		text string
		want int
	}{
		{name: "empty", text: "", want: 0},
		{name: "short", text: "abc", want: 1},
		{name: "exact", text: "abcd", want: 1},
		{name: "round up", text: "abcde", want: 2},
		{name: "trimmed", text: "  hello  ", want: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := EstimateTokens(tc.text); got != tc.want {
				t.Fatalf("EstimateTokens(%q) = %d, want %d", tc.text, got, tc.want)
			}
		})
	}
}

func TestLoadDir(t *testing.T) {
	dir := t.TempDir()
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(dir, name), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("a.txt", "score: 0.8\nfirst line\n")
	write("b.md", "second line\n")
	write("skip.json", "not loaded\n")

	got, err := LoadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("got %d snippets, want 2", len(got))
	}
	if got[0].ID != "a" || got[0].Text != "first line" || got[0].Score != 0.8 {
		t.Fatalf("unexpected first snippet: %+v", got[0])
	}
	if got[1].ID != "b" || got[1].Text != "second line" || got[1].Score != 1.0 {
		t.Fatalf("unexpected second snippet: %+v", got[1])
	}
}

func TestFit(t *testing.T) {
	snippets := []Snippet{
		{ID: "a", Text: "one two", Score: 0.2},
		{ID: "b", Text: "three", Score: 0.9},
		{ID: "c", Text: "four", Score: 0.5},
	}
	tests := []struct {
		name      string
		budget    int
		separator string
		wantText  string
		wantUsed  int
		wantIn    []string
		wantSkip  []string
	}{
		{
			name:      "all fit",
			budget:    7,
			separator: "---",
			wantText:  "three---four---one two",
			wantUsed:  7,
			wantIn:    []string{"b", "c", "a"},
			wantSkip:  nil,
		},
		{
			name:      "separator counts",
			budget:    4,
			separator: "---",
			wantText:  "three---four",
			wantUsed:  4,
			wantIn:    []string{"b", "c"},
			wantSkip:  []string{"a"},
		},
		{
			name:      "empty budget",
			budget:    0,
			separator: "---",
			wantText:  "",
			wantUsed:  0,
			wantIn:    nil,
			wantSkip:  []string{"b", "c", "a"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Fit(snippets, tc.budget, tc.separator)
			if err != nil {
				t.Fatal(err)
			}
			if got.Text != tc.wantText || got.Used != tc.wantUsed {
				t.Fatalf("Fit = %+v, want text %q used %d", got, tc.wantText, tc.wantUsed)
			}
			if !sameStrings(got.Included, tc.wantIn) {
				t.Fatalf("Included = %v, want %v", got.Included, tc.wantIn)
			}
			if !sameStrings(got.Skipped, tc.wantSkip) {
				t.Fatalf("Skipped = %v, want %v", got.Skipped, tc.wantSkip)
			}
		})
	}
}

func TestFitNegativeBudget(t *testing.T) {
	if _, err := Fit(nil, -1, "---"); err == nil {
		t.Fatal("expected error for negative budget")
	}
}

func sameStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
