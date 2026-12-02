// Package catalog loads the embedded chat wheel phrase catalog and the
// recommended layouts.
package catalog

import (
	"encoding/json"
	"fmt"
)

// Directions lists the on-screen position of each slot index (0..7). Wheel 2
// uses the same order for convars 8..15. Verified clockwise from the right
// (3 o'clock) against Dota 2's default wheel.
var Directions = [8]string{
	"right", "lower-right", "bottom", "lower-left",
	"left", "upper-left", "top", "upper-right",
}

// DefaultPhrases is Dota 2's stock wheel layout for chat_wheel_phrase_0..15.
var DefaultPhrases = [16]int{8, 1, 2, 3, 4, 5, 6, 7, 8, 1, 2, 3, 4, 5, 6, 7}

type PhraseItem struct {
	ID         int     `json:"id"`
	CategoryID string  `json:"categoryId"`
	Phrase     string  `json:"phrase"`
	PhraseZh   string  `json:"phraseZh"`
	LabelZh    string  `json:"labelZh"`
	PhraseRu   *string `json:"phraseRu"`
	LabelRu    *string `json:"labelRu"`
	Note       string  `json:"note,omitempty"`
	Legacy     bool    `json:"legacy"`
}

type Category struct {
	ID     string       `json:"id"`
	Name   string       `json:"name"`
	NameZh string       `json:"nameZh"`
	NameRu *string      `json:"nameRu"`
	Items  []PhraseItem `json:"items"`
}

type Catalog struct {
	SchemaVersion int        `json:"schemaVersion"`
	Categories    []Category `json:"categories"`
}

// Index returns all items keyed by phrase ID.
func (c *Catalog) Index() map[int]PhraseItem {
	m := make(map[int]PhraseItem)
	for _, cat := range c.Categories {
		for _, it := range cat.Items {
			m[it.ID] = it
		}
	}
	return m
}

// Count returns the total number of items.
func (c *Catalog) Count() int {
	n := 0
	for _, cat := range c.Categories {
		n += len(cat.Items)
	}
	return n
}

type AltClickPing struct {
	Key   string `json:"key"`
	Label string `json:"label"`
	How   string `json:"how"`
}

type LayoutSlot struct {
	Slot        int      `json:"slot"`
	ConvarIndex int      `json:"convarIndex"`
	Direction   string   `json:"direction"`
	ID          int      `json:"id"`
	Phrase      string   `json:"phrase"`
	Tags        []string `json:"tags"`
	Reason      string   `json:"reason"`
}

type LayoutWheel struct {
	Name      string       `json:"name"`
	Principle string       `json:"principle"`
	Slots     []LayoutSlot `json:"slots"`
}

type RecommendedLayout struct {
	SchemaVersion int `json:"schemaVersion"`
	Wheels        struct {
		Wheel1 LayoutWheel `json:"wheel1"`
		Wheel2 LayoutWheel `json:"wheel2"`
	} `json:"wheels"`
	AltClickPings []AltClickPing `json:"altClickPings"`
}

// Phrases flattens both wheels into the 16-slot convar order.
func (r *RecommendedLayout) Phrases() ([16]int, error) {
	var out [16]int
	filled := [16]bool{}
	for _, w := range []LayoutWheel{r.Wheels.Wheel1, r.Wheels.Wheel2} {
		for _, s := range w.Slots {
			if s.ConvarIndex < 0 || s.ConvarIndex > 15 || filled[s.ConvarIndex] {
				return out, fmt.Errorf("catalog: invalid convarIndex %d", s.ConvarIndex)
			}
			out[s.ConvarIndex] = s.ID
			filled[s.ConvarIndex] = true
		}
	}
	for i, ok := range filled {
		if !ok {
			return out, fmt.Errorf("catalog: layout missing convar %d", i)
		}
	}
	return out, nil
}

// Load parses the embedded items and recommended-layout JSON documents.
func Load(itemsJSON, layoutsJSON []byte) (*Catalog, *RecommendedLayout, error) {
	var raw struct {
		SchemaVersion int   `json:"schemaVersion"`
		LegacyIDs     []int `json:"legacyItemIds"`
		Categories    []struct {
			ID     string  `json:"id"`
			Name   string  `json:"name"`
			NameZh string  `json:"nameZh"`
			NameRu *string `json:"nameRu"`
			Items  []struct {
				ID       int     `json:"id"`
				Phrase   string  `json:"phrase"`
				PhraseZh string  `json:"phraseZh"`
				LabelZh  string  `json:"labelZh"`
				PhraseRu *string `json:"phraseRu"`
				LabelRu  *string `json:"labelRu"`
				Note     string  `json:"note"`
			} `json:"items"`
		} `json:"categories"`
	}
	if err := json.Unmarshal(itemsJSON, &raw); err != nil {
		return nil, nil, fmt.Errorf("catalog: parse items: %w", err)
	}
	legacy := make(map[int]bool, len(raw.LegacyIDs))
	for _, id := range raw.LegacyIDs {
		legacy[id] = true
	}

	cat := &Catalog{SchemaVersion: raw.SchemaVersion}
	seen := make(map[int]bool)
	for _, rc := range raw.Categories {
		c := Category{ID: rc.ID, Name: rc.Name, NameZh: rc.NameZh, NameRu: rc.NameRu}
		for _, ri := range rc.Items {
			if seen[ri.ID] {
				return nil, nil, fmt.Errorf("catalog: duplicate phrase id %d", ri.ID)
			}
			seen[ri.ID] = true
			c.Items = append(c.Items, PhraseItem{
				ID: ri.ID, CategoryID: rc.ID, Phrase: ri.Phrase,
				PhraseZh: ri.PhraseZh, LabelZh: ri.LabelZh,
				PhraseRu: ri.PhraseRu, LabelRu: ri.LabelRu,
				Note: ri.Note, Legacy: legacy[ri.ID],
			})
		}
		cat.Categories = append(cat.Categories, c)
	}

	var layout RecommendedLayout
	if err := json.Unmarshal(layoutsJSON, &layout); err != nil {
		return nil, nil, fmt.Errorf("catalog: parse layouts: %w", err)
	}
	if _, err := layout.Phrases(); err != nil {
		return nil, nil, err
	}
	return cat, &layout, nil
}
