// Package config reads and surgically edits the chat wheel convars stored in
// Dota 2's user_convars_0_slot0.vcfg.
package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"dota2-chat-wheel-quick-config/internal/catalog"
	"dota2-chat-wheel-quick-config/internal/steam"
	"dota2-chat-wheel-quick-config/internal/vdf"
)

const (
	SlotCount      = 16
	MaxBackups     = 10
	convarsName    = "user_convars_0_slot0"
	phrasePrefix   = "chat_wheel_phrase_"
	emoticonPrefix = "chat_wheel_emoticon_"
)

type Keybinds struct {
	ChatWheel     string `json:"chatWheel"`
	ChatWheel2    string `json:"chatWheel2"`
	HeroChatWheel string `json:"heroChatWheel"`
}

type WheelConfig struct {
	Phrases   [SlotCount]int `json:"phrases"`
	Emoticons [SlotCount]int `json:"emoticons"`
	Keybinds  Keybinds       `json:"keybinds"`
	// Exists is false when the account has no convars file yet (defaults are shown).
	Exists bool `json:"exists"`
}

type SlotDiff struct {
	Slot          int  `json:"slot"`
	Old           int  `json:"old"`
	New           int  `json:"new"`
	OldEmoticon   int  `json:"oldEmoticon"`
	ClearEmoticon bool `json:"clearEmoticon"`
}

type ApplyResult struct {
	Skipped    bool       `json:"skipped"`
	Changed    []SlotDiff `json:"changed"`
	BackupID   string     `json:"backupId"`
	TargetPath string     `json:"targetPath"`
}

type BackupEntry struct {
	ID   string `json:"id"`
	Time string `json:"time"`
	Size int64  `json:"size"`
}

// Read loads the wheel configuration for an account. A missing file yields
// Dota 2's default wheel.
func Read(acc steam.Account) (*WheelConfig, error) {
	cfg := &WheelConfig{Phrases: catalog.DefaultPhrases}
	cfg.Keybinds = readKeybinds(acc.KeybindsPath)

	src := sourcePath(acc)
	if src == "" {
		return cfg, nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return nil, err
	}
	convars, _, err := vdf.ParseConvars(data)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", src, err)
	}
	cfg.Exists = true
	cfg.Phrases, cfg.Emoticons = slotsFromConvars(convars)
	return cfg, nil
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// sourcePath picks the file to read: the local convars, else the Steam Cloud copy.
func sourcePath(acc steam.Account) string {
	if fileExists(acc.LocalConvarsPath) {
		return acc.LocalConvarsPath
	}
	if fileExists(acc.RemoteConvarsPath) {
		return acc.RemoteConvarsPath
	}
	return ""
}

// slotsFromConvars applies stored values over Dota 2's defaults. Phrase ID 0 is
// the valid "Okay." phrase, so it must not be read as "unbound".
func slotsFromConvars(convars map[string]string) (phrases, emoticons [SlotCount]int) {
	phrases = catalog.DefaultPhrases
	lower := make(map[string]string, len(convars))
	for k, v := range convars {
		lower[strings.ToLower(k)] = v
	}
	for i := 0; i < SlotCount; i++ {
		if v, ok := lower[phrasePrefix+strconv.Itoa(i)]; ok {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				phrases[i] = n
			}
		}
		if v, ok := lower[emoticonPrefix+strconv.Itoa(i)]; ok {
			if n, err := strconv.Atoi(v); err == nil && n >= 0 {
				emoticons[i] = n
			}
		}
	}
	return
}

func readKeybinds(path string) Keybinds {
	var kb Keybinds
	if path == "" {
		return kb
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return kb
	}
	root, err := vdf.ParseLiteral(data)
	if err != nil {
		return kb
	}
	scope := root
	if keys := root.FindChildFold("Keys"); keys != nil && keys.IsBlock {
		scope = keys
		if bindings := keys.FindChildFold("Bindings"); bindings != nil && bindings.IsBlock {
			scope = bindings
		}
	} else if bindings := root.FindChildFold("Bindings"); bindings != nil && bindings.IsBlock {
		scope = bindings
	}
	kb.ChatWheel = findKey(scope, "ChatWheel")
	kb.ChatWheel2 = findKey(scope, "ChatWheel2")
	kb.HeroChatWheel = findKey(scope, "HeroChatWheel")
	return kb
}

// findKey searches n depth-first for a block matching name (case-insensitive)
// that carries a "Key" value, returning the last match (including "" unbinds).
func findKey(n *vdf.Node, name string) string {
	val, _ := findLastKey(n, name)
	return val
}

func findLastKey(n *vdf.Node, name string) (string, bool) {
	var last string
	var found bool
	for _, c := range n.Children {
		if !c.IsBlock {
			continue
		}
		if strings.EqualFold(c.Key, name) {
			if keyNode := c.FindChildFold("Key"); keyNode != nil && !keyNode.IsBlock {
				last = keyNode.Value
				found = true
			}
		}
		if subVal, subFound := findLastKey(c, name); subFound {
			last = subVal
			found = true
		}
	}
	return last, found
}

// ComputeDiff lists the slots that differ between current and desired.
func ComputeDiff(current, desired, currentEmoticons [SlotCount]int, clearEmoticons bool) []SlotDiff {
	diffs := []SlotDiff{}
	for i := 0; i < SlotCount; i++ {
		if current[i] == desired[i] {
			continue
		}
		diffs = append(diffs, SlotDiff{
			Slot: i, Old: current[i], New: desired[i],
			OldEmoticon:   currentEmoticons[i],
			ClearEmoticon: clearEmoticons && currentEmoticons[i] != 0,
		})
	}
	return diffs
}

func validate(desired [SlotCount]int) error {
	for i, id := range desired {
		if id < 0 {
			return fmt.Errorf("slot %d: invalid phrase id %d", i, id)
		}
	}
	return nil
}

// Preview computes the diff Apply would write, without touching any file.
func Preview(acc steam.Account, desired [SlotCount]int, clearEmoticons bool) ([]SlotDiff, error) {
	if err := validate(desired); err != nil {
		return nil, err
	}
	cur, err := Read(acc)
	if err != nil {
		return nil, err
	}
	return ComputeDiff(cur.Phrases, desired, cur.Emoticons, clearEmoticons), nil
}

// Apply writes the desired phrases into the account's local convars file,
// keeping every unrelated convar intact. A timestamped backup of the previous
// file is stored under backupBase. Nothing is written when nothing changes.
func Apply(acc steam.Account, desired [SlotCount]int, clearEmoticons bool, backupBase string) (*ApplyResult, error) {
	if err := validate(desired); err != nil {
		return nil, err
	}
	target := acc.LocalConvarsPath
	if target == "" {
		return nil, errors.New("config: account has no local convars path")
	}

	src := sourcePath(acc)
	convars := map[string]string{}
	eol := "\n"
	if runtime.GOOS == "windows" {
		eol = "\r\n"
	}
	var original []byte
	if src != "" {
		var err error
		if original, err = os.ReadFile(src); err != nil {
			return nil, err
		}
		if convars, eol, err = vdf.ParseConvars(original); err != nil {
			return nil, fmt.Errorf("parse %s: %w", src, err)
		}
	}

	curPhrases, curEmoticons := slotsFromConvars(convars)
	diffs := ComputeDiff(curPhrases, desired, curEmoticons, clearEmoticons)
	res := &ApplyResult{Changed: diffs, TargetPath: target}
	if len(diffs) == 0 {
		res.Skipped = true
		return res, nil
	}

	if original != nil {
		id, err := writeBackup(backupBase, acc.AccountID, original)
		if err != nil {
			return nil, fmt.Errorf("backup: %w", err)
		}
		res.BackupID = id
	}

	updates := make(map[string]string, len(diffs)*2)
	for _, d := range diffs {
		updates[phrasePrefix+strconv.Itoa(d.Slot)] = strconv.Itoa(d.New)
		if d.ClearEmoticon {
			updates[emoticonPrefix+strconv.Itoa(d.Slot)] = "0"
		}
	}
	var out []byte
	if original != nil {
		var err error
		if out, err = vdf.UpdateConvars(original, updates, eol); err != nil {
			return nil, err
		}
	} else {
		out = vdf.FormatConvars(updates, eol)
	}
	if err := AtomicWrite(target, out); err != nil {
		return nil, err
	}
	return res, nil
}

// AtomicWrite writes data to path via a sibling temp file + fsync + rename.
func AtomicWrite(path string, data []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	cleanup := func() { _ = os.Remove(tmpName) }
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		cleanup()
		return err
	}
	if err := tmp.Close(); err != nil {
		cleanup()
		return err
	}
	if err := os.Chmod(tmpName, 0o644); err != nil {
		cleanup()
		return err
	}
	for attempt := 0; ; attempt++ {
		err = os.Rename(tmpName, path)
		if err == nil {
			return nil
		}
		// Retry briefly on Windows where AV scanners or Steam Cloud can hold transient sharing locks.
		if runtime.GOOS != "windows" || attempt >= 3 {
			cleanup()
			return err
		}
		time.Sleep(15 * time.Millisecond)
	}
}

// Backup IDs are the file names. The fixed-width timestamp makes name order
// chronological.
var backupIDPattern = regexp.MustCompile(`^` + convarsName + `\.\d{8}-\d{6}-\d{9}\.vcfg$`)

var accountIDPattern = regexp.MustCompile(`^\d+$`)

func backupDir(base, accountID string) (string, error) {
	if base == "" || !accountIDPattern.MatchString(accountID) {
		return "", errors.New("config: invalid backup location")
	}
	return filepath.Join(base, accountID), nil
}

func writeBackup(base, accountID string, data []byte) (string, error) {
	dir, err := backupDir(base, accountID)
	if err != nil {
		return "", err
	}
	now := time.Now().UTC()
	var id string
	for i := 0; i < 1000; i++ {
		id = fmt.Sprintf("%s.%s-%09d.vcfg", convarsName, now.Format("20060102-150405"), now.Nanosecond())
		if _, err := os.Stat(filepath.Join(dir, id)); err != nil {
			break
		}
		now = now.Add(time.Nanosecond)
	}
	if err := AtomicWrite(filepath.Join(dir, id), data); err != nil {
		return "", err
	}
	pruneBackups(dir)
	return id, nil
}

func pruneBackups(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	var ids []string
	for _, e := range entries {
		if backupIDPattern.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	sort.Strings(ids)
	for len(ids) > MaxBackups {
		_ = os.Remove(filepath.Join(dir, ids[0]))
		ids = ids[1:]
	}
}

// ListBackups returns the account's backups, newest first.
func ListBackups(base, accountID string) ([]BackupEntry, error) {
	dir, err := backupDir(base, accountID)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if errors.Is(err, os.ErrNotExist) {
		return []BackupEntry{}, nil
	}
	if err != nil {
		return nil, err
	}
	out := []BackupEntry{}
	for _, e := range entries {
		if !backupIDPattern.MatchString(e.Name()) {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		out = append(out, BackupEntry{ID: e.Name(), Time: info.ModTime().Format(time.RFC3339), Size: info.Size()})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID > out[j].ID })
	return out, nil
}

// RestoreBackup replaces the account's local convars with a stored backup. The
// current file is backed up first so a restore can itself be undone.
func RestoreBackup(base string, acc steam.Account, backupID string) error {
	if acc.LocalConvarsPath == "" {
		return errors.New("config: account has no local convars path")
	}
	if !backupIDPattern.MatchString(backupID) {
		return errors.New("config: invalid backup id")
	}
	dir, err := backupDir(base, acc.AccountID)
	if err != nil {
		return err
	}
	data, err := os.ReadFile(filepath.Join(dir, backupID))
	if err != nil {
		return err
	}
	if _, _, err := vdf.ParseConvars(data); err != nil {
		return fmt.Errorf("backup is not a valid convars file: %w", err)
	}
	cur, err := os.ReadFile(acc.LocalConvarsPath)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("read current config before restore: %w", err)
	}
	if err == nil {
		if _, err := writeBackup(base, acc.AccountID, cur); err != nil {
			return fmt.Errorf("backup before restore: %w", err)
		}
	}
	return AtomicWrite(acc.LocalConvarsPath, data)
}
