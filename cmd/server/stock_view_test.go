package main

import "testing"

func TestFoldStockSearchIgnoresCaseAccentsAndLikeWildcards(t *testing.T) {
	cases := map[string]string{
		"Açúcar":    "acucar",
		"  Feijão ": "feijao",
		"50%_off":   `50\%\_off`,
		`a\b`:       `a\\b`,
	}
	for in, want := range cases {
		if got := foldStockSearch(in); got != want {
			t.Fatalf("foldStockSearch(%q)=%q, want %q", in, got, want)
		}
	}
	if len([]rune(stockAccentsFrom)) != len([]rune(stockAccentsTo)) {
		t.Fatalf("accent tables have different lengths")
	}
}
