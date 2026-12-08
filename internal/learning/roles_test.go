package learning

import (
	"strings"
	"testing"

	contentfs "github.com/leo-aa88/koinedidasko/content"
	"github.com/leo-aa88/koinedidasko/internal/content"
)

// Every piece of every form of every verb says what it contributes; a form
// learned as one whole word, and an ending that is not there, say nothing.
func TestEveryPieceOfEveryVerbHasARole(t *testing.T) {
	b, err := content.Load(contentfs.Bundle())
	if err != nil {
		t.Fatal(err)
	}
	s := &Service{B: b}
	verbs := map[string]bool{}
	pieces := 0
	for i := range b.Forms {
		f := &b.Forms[i]
		w := s.Worked(f)
		verbs[f.LexemeID] = true
		for _, blk := range w.Blocks {
			pieces++
			silent := blk.Kind == content.BlockWhole || blk.Label == "no personal ending"
			if silent != (blk.Role == "") {
				t.Errorf("%s: piece %q (%s, %q) has role %q", f.ID, blk.Text, blk.Kind, blk.Label, blk.Role)
			}
			if blk.Kind == content.BlockStem && strings.HasPrefix(blk.Role, "meaning: to ") {
				t.Errorf("%s: stem role %q keeps the infinitive's \"to\"", f.ID, blk.Role)
			}
		}
	}
	if len(verbs) != 60 {
		t.Errorf("forms of %d verbs were checked, want all 60", len(verbs))
	}
	if pieces == 0 {
		t.Error("no pieces were checked")
	}
}
