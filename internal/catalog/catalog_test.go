package catalog

import (
	"os"
	"testing"
)

func load(t *testing.T) (*Catalog, *RecommendedLayout) {
	t.Helper()
	items, err := os.ReadFile("../../chat-wheel-items.json")
	if err != nil {
		t.Fatal(err)
	}
	layouts, err := os.ReadFile("../../recommended-layouts.json")
	if err != nil {
		t.Fatal(err)
	}
	c, r, err := Load(items, layouts)
	if err != nil {
		t.Fatal(err)
	}
	return c, r
}

func TestCatalogContents(t *testing.T) {
	c, _ := load(t)
	if c.Count() != 87 {
		t.Fatalf("items = %d, want 87", c.Count())
	}
	idx := c.Index()
	legacy := 0
	for id, it := range idx {
		if it.PhraseZh == "" || it.LabelZh == "" || it.Phrase == "" {
			t.Errorf("item %d has empty text", id)
		}
		if it.Legacy {
			legacy++
		}
	}
	if legacy != 3 || !idx[39].Legacy || !idx[40].Legacy || !idx[44].Legacy {
		t.Errorf("legacy items wrong: %d", legacy)
	}
	for _, cat := range c.Categories {
		if cat.ID == "flavor" && cat.NameZh != "情感" {
			t.Errorf("flavor nameZh = %q", cat.NameZh)
		}
	}
	if idx[0].Phrase != "Okay." {
		t.Errorf("id 0 should be Okay., got %q", idx[0].Phrase)
	}
}

func TestRecommendedLayout(t *testing.T) {
	c, r := load(t)
	phrases, err := r.Phrases()
	if err != nil {
		t.Fatal(err)
	}
	idx := c.Index()
	for i, id := range phrases {
		if _, ok := idx[id]; !ok {
			t.Errorf("slot %d references unknown id %d", i, id)
		}
	}
	// Verified mapping: slot 0 = right, slot 6 = top.
	if phrases[0] != 21 || phrases[6] != 1 || phrases[8] != 0 || phrases[14] != 15 {
		t.Errorf("unexpected slot mapping: %v", phrases)
	}
	for _, w := range [][]LayoutSlot{r.Wheels.Wheel1.Slots, r.Wheels.Wheel2.Slots} {
		for _, s := range w {
			if s.Direction != Directions[s.Slot] {
				t.Errorf("slot %d direction %q != %q", s.Slot, s.Direction, Directions[s.Slot])
			}
		}
	}
	if len(r.AltClickPings) != 4 {
		t.Errorf("pings = %d", len(r.AltClickPings))
	}
}
