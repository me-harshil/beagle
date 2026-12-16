package ui

import (
	"slices"
	"testing"

	"github.com/beagle-oci/beagle/internal/meta"
)

func columnTitles(v *tagsView) []string {
	titles := make([]string, len(v.columns))
	for i, c := range v.columns {
		titles[i] = c.column.title
	}
	return titles
}

func TestTagsLabelColumn(t *testing.T) {
	v := newTagsView("team/api")
	v.setColumns(meta.Capabilities{Pushed: true, Labels: true})
	if !slices.Contains(columnTitles(v), "LABELS") {
		t.Fatalf("columns = %v, want a LABELS column", columnTitles(v))
	}

	// The column shows the registry's labels, and a dash when a tag has none.
	v.all = []*tagItem{
		{name: "1.0", meta: &meta.TagInfo{Labels: []string{"approved", "prod"}}},
		{name: "2.0", meta: &meta.TagInfo{}},
	}
	var labelled tagColumn
	for _, c := range v.columns {
		if c.column.title == "LABELS" {
			labelled = c
		}
	}
	if got := labelled.value(v.all[0]); got != "approved,prod" {
		t.Errorf("LABELS for 1.0 = %q", got)
	}
	if got := labelled.value(v.all[1]); got != "-" {
		t.Errorf("LABELS for 2.0 = %q, want a dash", got)
	}

	// Providers that do not report labels get no column at all.
	v.setColumns(meta.Capabilities{Pushed: true})
	if slices.Contains(columnTitles(v), "LABELS") {
		t.Errorf("columns = %v, want no LABELS column", columnTitles(v))
	}
}

func TestTagsLabelColumnDroppedWhenNoTagHasLabels(t *testing.T) {
	v := newTagsView("team/api")
	v.setColumns(meta.Capabilities{Labels: true})
	v.all = []*tagItem{{name: "1.0"}}
	v.update(nil, tagMetaMsg{gen: v.gen, infos: map[string]meta.TagInfo{"1.0": {Digest: "sha256:0"}}})
	if slices.Contains(columnTitles(v), "LABELS") {
		t.Fatalf("columns = %v, want the LABELS column dropped for a repository without labels", columnTitles(v))
	}
}
