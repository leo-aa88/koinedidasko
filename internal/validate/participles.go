package validate

import (
	"path/filepath"
	"slices"

	"github.com/leo-aa88/koinedidasko/internal/content"
	"github.com/leo-aa88/koinedidasko/internal/corpus"
	"github.com/leo-aa88/koinedidasko/internal/greek"
)

// participles checks what is particular to participles (ADR 0019): the other
// cells a spelling can be, and the article, which is corpus data and must be
// exactly what the import derived.
func (v *validator) participles(opt Options) {
	b := v.b
	byParadigm := map[string][]*content.Form{}
	for i := range b.Forms {
		f := &b.Forms[i]
		if !f.Features.IsParticiple() {
			if len(f.AlsoCells) > 0 {
				v.err("participles", f.ID, "a finite form has no other cells")
			}
			continue
		}
		v.rep.Stats["forms.participles"]++
		byParadigm[f.ParadigmID] = append(byParadigm[f.ParadigmID], f)
		for _, c := range f.AlsoCells {
			if _, ok := content.ParseNominal(c); !ok || c == f.Features.Cell() {
				v.err("participles", f.ID, "%q is not another cell of this form", c)
			}
		}
	}
	// Two forms of a paradigm spelled alike must each name the other's cell,
	// or a right answer would be graded wrong.
	for _, forms := range byParadigm {
		for _, f := range forms {
			for _, o := range forms {
				if f != o && greek.AccentKey(f.Surface) == greek.AccentKey(o.Surface) && !slices.Contains(f.AlsoCells, o.Features.Cell()) {
					v.err("participles", f.ID, "%s is also %s, which the form does not say", f.Surface, o.Features.Cell())
				}
			}
		}
	}
	var article []corpus.Article
	if err := readJSON(filepath.Join(opt.CorpusDir, "article.json"), &article); err != nil {
		v.err("article", "article.json", "%v", err)
		return
	}
	have := map[string]content.Article{}
	for _, a := range b.Articles {
		have[a.Cell] = a
	}
	for _, a := range article {
		if have[a.Cell] != content.Article(a) {
			v.err("article", a.Cell, "the bundle does not match the corpus extract (%s, %d×)", a.Form, a.Count)
		}
	}
	if len(b.Articles) != len(content.NominalCells) || len(article) != len(b.Articles) {
		v.err("article", "article.json", "%d cells, want %d", len(b.Articles), len(content.NominalCells))
	}
}
