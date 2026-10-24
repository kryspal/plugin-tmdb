package main

import (
	"context"
	"testing"

	pluginv1 "github.com/kryspal/plugin-sdk/pluginv1"
)

func TestConfirmedIndex(t *testing.T) {
	for _, tc := range []struct {
		name   string
		scores []float64
		want   int
	}{
		{"nothing found", nil, -1},
		{"single exact match", []float64{1}, 0},
		{"single weak match", []float64{0.85}, -1},
		{"on the line", []float64{0.9}, 0},
		{"clear lead", []float64{1, 0.8}, 0},
		{"lead of exactly the margin", []float64{1, 0.9}, 0},
		{"two equal matches", []float64{1, 1}, -1},
		{"close second", []float64{0.95, 0.9}, -1},
		{"high but second close", []float64{0.92, 0.85}, -1},
		{"below the line", []float64{0.89, 0.2}, -1},
	} {
		if got := confirmedIndex(tc.scores); got != tc.want {
			t.Errorf("%s: confirmedIndex(%v) = %d, want %d", tc.name, tc.scores, got, tc.want)
		}
	}
}

func confirmedIDs(r *pluginv1.SearchResponse) []string {
	var ids []string
	for _, c := range r.GetCandidates() {
		if c.GetConfirmed() {
			ids = append(ids, c.GetId())
		}
	}
	return ids
}

// A name search confirms the first candidate only when it is a clear match; the limit does not hide the second candidate from that decision.
func TestNameSearchConfirmsOnlyAClearMatch(t *testing.T) {
	f := newAliasTMDB(t)
	f.results["movie|Zorblax Courier"] = []map[string]any{
		result(10, "Zorblax Courier", "Zorblax Courier", "2002-12-12"),
		result(12, "Quiet Harbor", "Quiet Harbor", "1999-01-01"),
	}
	p := f.provider(t)
	ctx := context.Background()
	r, err := p.Search(ctx, &pluginv1.SearchRequest{Type: pluginv1.ItemType_ITEM_TYPE_MOVIE, Name: "Zorblax Courier", Year: 2002})
	if err != nil {
		t.Fatal(err)
	}
	if ids := confirmedIDs(r); len(ids) != 1 || ids[0] != "10" || !r.GetCandidates()[0].GetConfirmed() {
		t.Errorf("clear match: confirmed %v", ids)
	}

	// Two works with the same title and year: nothing is confirmed, and a limit of 1 does not change that.
	f.results["movie|Twin Lantern"] = []map[string]any{
		result(20, "Twin Lantern", "Twin Lantern", "2010-04-01"),
		result(21, "Twin Lantern", "Twin Lantern", "2010-08-01"),
	}
	for _, limit := range []int32{0, 1} {
		r, err = p.Search(ctx, &pluginv1.SearchRequest{Type: pluginv1.ItemType_ITEM_TYPE_MOVIE, Name: "Twin Lantern", Year: 2010, Limit: limit})
		if err != nil {
			t.Fatal(err)
		}
		if ids := confirmedIDs(r); len(ids) != 0 {
			t.Errorf("limit %d, equal matches: confirmed %v", limit, ids)
		}
	}
}

// The first film is never confirmed for a query that names a sequel: the sequel guard keeps its score under the line.
func TestFirstFilmIsNotConfirmedForASequelQuery(t *testing.T) {
	f := newAliasTMDB(t)
	f.results["movie|Zorblax Courier II"] = []map[string]any{result(10, "Zorblax Courier", "Zorblax Courier", "2002-12-12")}
	f.results["movie|Zorblax Courier 2"] = []map[string]any{result(10, "Zorblax Courier", "Zorblax Courier", "2002-12-12")}
	r, err := f.provider(t).Search(context.Background(), &pluginv1.SearchRequest{Type: pluginv1.ItemType_ITEM_TYPE_MOVIE, Name: "Zorblax Courier II", Year: 2003})
	if err != nil {
		t.Fatal(err)
	}
	if ids := confirmedIDs(r); len(ids) != 0 {
		t.Errorf("first film confirmed for a sequel query: %v", ids)
	}
}

// A hinted search (name recognition) uses the same rule.
func TestHintedSearchConfirms(t *testing.T) {
	f := newHintTMDB(t)
	f.results["movie|Zorblax Chronicle"] = []map[string]any{movieHit(1, "Zorblax Chronicle", "Zorblax Chronicle", "2010-05-01", nil)}
	resp := search(t, f.provider(t), &pluginv1.SearchRequest{Type: pluginv1.ItemType_ITEM_TYPE_MOVIE, Name: "Zorblax Chronicle", Year: 2010,
		YearSource: pluginv1.YearSource_YEAR_SOURCE_PAREN, Titles: []*pluginv1.TitleHint{hint("Zorblax Chronicle", rolePrimary, 1)}})
	if ids := confirmedIDs(resp); len(ids) != 1 || ids[0] != "1" {
		t.Errorf("hinted exact match: confirmed %v", ids)
	}
	f2 := newHintTMDB(t)
	f2.results["movie|Zorblax Chronicle"] = []map[string]any{
		movieHit(1, "Zorblax Chronicle", "Zorblax Chronicle", "2010-05-01", nil),
		movieHit(2, "Zorblax Chronicle", "Zorblax Chronicle", "2010-06-01", nil),
	}
	resp = search(t, f2.provider(t), &pluginv1.SearchRequest{Type: pluginv1.ItemType_ITEM_TYPE_MOVIE, Name: "Zorblax Chronicle", Year: 2010,
		YearSource: pluginv1.YearSource_YEAR_SOURCE_PAREN, Titles: []*pluginv1.TitleHint{hint("Zorblax Chronicle", rolePrimary, 1)}})
	if ids := confirmedIDs(resp); len(ids) != 0 {
		t.Errorf("hinted equal matches: confirmed %v", ids)
	}
}
