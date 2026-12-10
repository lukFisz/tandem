package render

import (
	"testing"

	"github.com/lukFisz/tandem/internal/domain"
	"github.com/lukFisz/tandem/internal/domain/domaintest"
)

// The decision document stands alone, so ids the summary mentions become the items' titles
// (the export twin of the page's id chips, web/src/refs/ids.ts).
func TestExportResolvesIDsToTitles(t *testing.T) {
	summary := "Cookie (see t_1, b_1 and st_1); dropped o_1 from b_2.\n" +
		"Unknown t_9 stays. Not ids: xt_1, t_1x, src/b_2.go, `t_1`, https://x.io/t_1.\n" +
		"```\nt_1 in a fence\n```\nAnswered q_1 with o_3."
	st, _ := domaintest.Build(t,
		&domain.AddStage{Title: "Auth"},
		&domain.AddThread{Title: "Where should the token live?"},
		&domain.AddBlock{BlockContent: domain.BlockContent{Kind: domain.KindCode, Lang: "go", Text: "x := 1"}},
		&domain.AddBlock{BlockContent: domain.BlockContent{Kind: domain.KindVariants}, Variants: &domain.Variants{
			Title: "Storage", Options: []domain.VariantOption{{Title: "localStorage"}, {Title: "Cookie"}}}},
		&domain.Ask{Text: "Same-site?\nmore", Options: []string{"Lax", "Strict"}},
		&domain.ResolveThread{ThreadID: "t_1"},
		&domain.ProposeStageSummary{Text: summary},
		&domain.AcceptStageSummary{StageID: "st_1"},
	)
	got, err := Export(st, "")
	want := "# Test session\n\n## 1. Auth\n" +
		"Cookie (see “Where should the token live?”, “code 1 (go)” and “Auth”); dropped “localStorage” from “Storage”.\n" +
		"Unknown t_9 stays. Not ids: xt_1, t_1x, src/b_2.go, `t_1`, https://x.io/t_1.\n" +
		"```\nt_1 in a fence\n```\nAnswered “Same-site?” with “Lax”.\n"
	if err != nil || got != want {
		t.Fatalf("got  %q\nwant %q (err %v)", got, want, err)
	}
}

func TestBlockTitle(t *testing.T) {
	for _, c := range []struct {
		b    domain.Block
		want string
	}{
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindFile, Path: "a/b/c.go", FirstLine: 10, LineCount: 5}}, "c.go:10-14"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindFile, Path: "c.go"}}, "c.go"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindMarkdown, Text: "\n# Plan\nx"}}, "# Plan"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindMarkdown}}, "Document"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindCode}}, "code 3"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindVariants}}, "Variants"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindNote, Text: " hi \nthere"}}, "hi"},
		{domain.Block{ID: "b_3", BlockContent: domain.BlockContent{Kind: domain.KindNote}}, "Note"},
	} {
		if got := blockTitle(&c.b); got != c.want {
			t.Errorf("blockTitle(%+v) = %q, want %q", c.b.BlockContent, got, c.want)
		}
	}
}
