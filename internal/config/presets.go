package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"dota2-chat-wheel-quick-config/internal/catalog"
)

const (
	PresetRecommended = "recommended"
	PresetDefault     = "default"
	maxPresetName     = 64
	presetsFile       = "presets.json"
)

// Preset is a full 16-slot layout. Built-in presets use the reserved names
// "recommended" and "default", which the UI localizes.
type Preset struct {
	Name    string `json:"name"`
	Phrases []int  `json:"phrases"`
	BuiltIn bool   `json:"builtIn"`
}

var ErrReservedName = errors.New("config: preset name is reserved")

// BuiltInPresets returns the shipped presets.
func BuiltInPresets(rec *catalog.RecommendedLayout) ([]Preset, error) {
	recPhrases, err := rec.Phrases()
	if err != nil {
		return nil, err
	}
	recSlice := make([]int, SlotCount)
	copy(recSlice, recPhrases[:])
	defSlice := make([]int, SlotCount)
	copy(defSlice, catalog.DefaultPhrases[:])
	return []Preset{
		{Name: PresetRecommended, Phrases: recSlice, BuiltIn: true},
		{Name: PresetDefault, Phrases: defSlice, BuiltIn: true},
	}, nil
}

func isReserved(name string) bool {
	n := strings.ToLower(strings.TrimSpace(name))
	return n == PresetRecommended || n == PresetDefault
}

func normalizePreset(p Preset) (Preset, error) {
	p.Name = strings.TrimSpace(p.Name)
	if p.Name == "" || utf8.RuneCountInString(p.Name) > maxPresetName {
		return p, errors.New("config: preset name must be 1-64 characters")
	}
	if isReserved(p.Name) {
		return p, ErrReservedName
	}
	if len(p.Phrases) != SlotCount {
		return p, fmt.Errorf("config: preset needs %d phrases, got %d", SlotCount, len(p.Phrases))
	}
	var slots [SlotCount]int
	copy(slots[:], p.Phrases)
	if err := validate(slots); err != nil {
		return p, err
	}
	phrases := make([]int, SlotCount)
	copy(phrases, p.Phrases)
	p.Phrases = phrases
	p.BuiltIn = false
	return p, nil
}

// presetFile is the on-disk / import-export format.
type presetFile struct {
	SchemaVersion int    `json:"schemaVersion"`
	Name          string `json:"name"`
	Phrases       []int  `json:"phrases"`
}

// MarshalPresetJSON serializes a preset for sharing.
func MarshalPresetJSON(p Preset) ([]byte, error) {
	np, err := normalizePreset(p)
	if err != nil {
		return nil, err
	}
	return json.MarshalIndent(presetFile{SchemaVersion: 1, Name: np.Name, Phrases: np.Phrases}, "", "  ")
}

// ParsePresetJSON strictly validates an imported preset.
func ParsePresetJSON(data []byte) (Preset, error) {
	var f presetFile
	if err := json.Unmarshal(data, &f); err != nil {
		return Preset{}, fmt.Errorf("config: invalid preset file: %w", err)
	}
	if f.SchemaVersion != 1 {
		return Preset{}, fmt.Errorf("config: unsupported preset schemaVersion %d", f.SchemaVersion)
	}
	return normalizePreset(Preset{Name: f.Name, Phrases: f.Phrases})
}

// LoadUserPresets reads the user's saved presets; a missing file means none.
func LoadUserPresets(dir string) ([]Preset, error) {
	data, err := os.ReadFile(filepath.Join(dir, presetsFile))
	if errors.Is(err, os.ErrNotExist) {
		return []Preset{}, nil
	}
	if err != nil {
		return nil, err
	}
	var files []presetFile
	if err := json.Unmarshal(data, &files); err != nil {
		return nil, fmt.Errorf("config: corrupt %s: %w", presetsFile, err)
	}
	out := []Preset{}
	for _, f := range files {
		if np, err := normalizePreset(Preset{Name: f.Name, Phrases: f.Phrases}); err == nil {
			out = append(out, np)
		}
	}
	return out, nil
}

func saveUserPresets(dir string, presets []Preset) error {
	files := make([]presetFile, 0, len(presets))
	for _, p := range presets {
		files = append(files, presetFile{SchemaVersion: 1, Name: p.Name, Phrases: p.Phrases})
	}
	data, err := json.MarshalIndent(files, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(filepath.Join(dir, presetsFile), data)
}

// SaveUserPreset adds or replaces (by name, case-insensitive) a user preset.
func SaveUserPreset(dir string, p Preset) ([]Preset, error) {
	p, err := normalizePreset(p)
	if err != nil {
		return nil, err
	}
	existing, err := LoadUserPresets(dir)
	if err != nil {
		return nil, err
	}
	replaced := false
	for i := range existing {
		if strings.EqualFold(existing[i].Name, p.Name) {
			existing[i] = p
			replaced = true
		}
	}
	if !replaced {
		existing = append(existing, p)
	}
	if err := saveUserPresets(dir, existing); err != nil {
		return nil, err
	}
	return existing, nil
}

// DeleteUserPreset removes a user preset by name (no-op when absent).
func DeleteUserPreset(dir, name string) ([]Preset, error) {
	existing, err := LoadUserPresets(dir)
	if err != nil {
		return nil, err
	}
	kept := existing[:0]
	for _, p := range existing {
		if !strings.EqualFold(p.Name, strings.TrimSpace(name)) {
			kept = append(kept, p)
		}
	}
	if err := saveUserPresets(dir, kept); err != nil {
		return nil, err
	}
	return kept, nil
}
