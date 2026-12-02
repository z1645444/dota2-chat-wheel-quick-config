package config

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"dota2-chat-wheel-quick-config/internal/catalog"
	"dota2-chat-wheel-quick-config/internal/steam"
)

const baseVcfg = "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"chat_sound\"\t\t\"true\"\n\t\t\"chat_wheel_emoticon_3\"\t\t\"1234\"\n\t\t\"chat_wheel_phrase_0\"\t\t\"0\"\n\t\t\"chat_wheel_phrase_3\"\t\t\"120001\"\n\t\t\"zoom_sensitivity_ratio\"\t\t\"1.000000\"\n\t}\n}\n"

func newAccount(t *testing.T, content string) (steam.Account, string) {
	t.Helper()
	dir := t.TempDir()
	acc := steam.Account{
		AccountID:        "157630612",
		LocalConvarsPath: filepath.Join(dir, "userdata", "157630612", "570", "local", "cfg", "user_convars_0_slot0.vcfg"),
		KeybindsPath:     filepath.Join(dir, "dotakeys_personal.lst"),
	}
	if content != "" {
		if err := os.MkdirAll(filepath.Dir(acc.LocalConvarsPath), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(acc.LocalConvarsPath, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return acc, filepath.Join(dir, "backups")
}

func TestReadKeepsPhraseZeroAndUnknownIDs(t *testing.T) {
	acc, _ := newAccount(t, baseVcfg)
	cfg, err := Read(acc)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Phrases[0] != 0 {
		t.Errorf("slot 0 = %d, want 0 (Okay.)", cfg.Phrases[0])
	}
	if cfg.Phrases[3] != 120001 || cfg.Emoticons[3] != 1234 {
		t.Errorf("slot 3 = %d / %d", cfg.Phrases[3], cfg.Emoticons[3])
	}
	if cfg.Phrases[1] != 1 || cfg.Phrases[8] != 8 { // defaults fill the gaps
		t.Errorf("defaults not applied: %v", cfg.Phrases)
	}
	if !cfg.Exists {
		t.Error("Exists should be true")
	}
}

func TestReadMissingFileGivesDefaults(t *testing.T) {
	acc, _ := newAccount(t, "")
	cfg, err := Read(acc)
	if err != nil || cfg.Exists || cfg.Phrases != catalog.DefaultPhrases {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestApplyPreservesUnrelatedAndBacksUp(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	desired, _ := Read(acc)
	d := desired.Phrases
	d[3] = 21 // replaces the Dota Plus id; emoticon must be cleared on request
	d[5] = 80

	res, err := Apply(acc, d, true, backups)
	if err != nil {
		t.Fatal(err)
	}
	if res.Skipped || len(res.Changed) != 2 || res.BackupID == "" {
		t.Fatalf("res = %+v", res)
	}
	out, _ := os.ReadFile(acc.LocalConvarsPath)
	text := string(out)
	for _, want := range []string{
		"\"chat_sound\"\t\t\"true\"", "\"zoom_sensitivity_ratio\"\t\t\"1.000000\"",
		"\"chat_wheel_phrase_0\"\t\t\"0\"", "\"chat_wheel_phrase_3\"\t\t\"21\"",
		"\"chat_wheel_phrase_5\"\t\t\"80\"", "\"chat_wheel_emoticon_3\"\t\t\"0\"",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	bk, err := os.ReadFile(filepath.Join(backups, acc.AccountID, res.BackupID))
	if err != nil || string(bk) != baseVcfg {
		t.Errorf("backup mismatch: %v", err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(acc.LocalConvarsPath), ".tmp-*")); len(left) != 0 {
		t.Errorf("temp files left behind: %v", left)
	}
}

func TestApplyKeepsEmoticonWhenNotCleared(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	cur, _ := Read(acc)
	d := cur.Phrases
	d[3] = 21
	if _, err := Apply(acc, d, false, backups); err != nil {
		t.Fatal(err)
	}
	out, _ := os.ReadFile(acc.LocalConvarsPath)
	if !strings.Contains(string(out), "\"chat_wheel_emoticon_3\"\t\t\"1234\"") {
		t.Error("emoticon should be untouched")
	}
}

func TestApplyNoChangeIsSkipped(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	cur, _ := Read(acc)
	res, err := Apply(acc, cur.Phrases, true, backups)
	if err != nil || !res.Skipped || res.BackupID != "" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	if _, err := os.Stat(backups); !os.IsNotExist(err) {
		t.Error("no backup dir should be created")
	}
	out, _ := os.ReadFile(acc.LocalConvarsPath)
	if string(out) != baseVcfg {
		t.Error("file must be untouched")
	}
}

func TestApplyCreatesFileWhenMissing(t *testing.T) {
	acc, backups := newAccount(t, "")
	d := catalog.DefaultPhrases
	d[0] = 12
	res, err := Apply(acc, d, false, backups)
	if err != nil || res.BackupID != "" {
		t.Fatalf("res=%+v err=%v", res, err)
	}
	cfg, err := Read(acc)
	if err != nil || cfg.Phrases[0] != 12 {
		t.Fatalf("cfg=%+v err=%v", cfg, err)
	}
}

func TestApplyRejectsNegativeID(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	d := catalog.DefaultPhrases
	d[2] = -1
	if _, err := Apply(acc, d, false, backups); err == nil {
		t.Fatal("expected error")
	}
}

func TestBackupRetentionAndRestore(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	cur, _ := Read(acc)
	d := cur.Phrases
	var firstID string
	backedUpSlot1 := map[string]int{}
	prevSlot1 := cur.Phrases[1]
	for i := 0; i < MaxBackups+3; i++ {
		d[1] = 100 + i
		res, err := Apply(acc, d, false, backups)
		if err != nil {
			t.Fatal(err)
		}
		backedUpSlot1[res.BackupID] = prevSlot1
		prevSlot1 = d[1]
		if i == 0 {
			firstID = res.BackupID
		}
	}
	list, err := ListBackups(backups, acc.AccountID)
	if err != nil || len(list) != MaxBackups {
		t.Fatalf("backups = %d, err=%v", len(list), err)
	}
	for i := 1; i < len(list); i++ {
		if list[i-1].ID <= list[i].ID {
			t.Fatal("backups not newest-first")
		}
	}
	if _, err := os.Stat(filepath.Join(backups, acc.AccountID, firstID)); !os.IsNotExist(err) {
		t.Error("oldest backup should have been pruned")
	}

	targetID := list[len(list)-1].ID
	if err := RestoreBackup(backups, acc, targetID); err != nil {
		t.Fatal(err)
	}
	after, _ := ListBackups(backups, acc.AccountID)
	if len(after) != MaxBackups { // restore backs up current, then prunes
		t.Errorf("after restore: %d backups", len(after))
	}
	restored, err := Read(acc)
	if err != nil {
		t.Fatal(err)
	}
	if restored.Phrases[1] != backedUpSlot1[targetID] {
		t.Errorf("restored slot 1 = %d, want %d", restored.Phrases[1], backedUpSlot1[targetID])
	}
	if restored.Phrases[0] != 0 || restored.Phrases[3] != 120001 {
		t.Errorf("restored phrases = %v", restored.Phrases)
	}
}

func TestRestoreRejectsTraversal(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	for _, id := range []string{
		"../../etc/passwd", "user_convars_0_slot0.x.vcfg", "", "../user_convars_0_slot0.20240101-000000-000000000.vcfg",
	} {
		if err := RestoreBackup(backups, acc, id); err == nil {
			t.Errorf("id %q accepted", id)
		}
	}
	bad := acc
	bad.AccountID = "../x"
	if _, err := ListBackups(backups, bad.AccountID); err == nil {
		t.Error("bad account id accepted")
	}
}

func TestKeybinds(t *testing.T) {
	acc, _ := newAccount(t, baseVcfg)
	lst := "\"Keys\"\n{\n\t\"Bindings\"\n\t{\n\t\t\"ChatWheel\"\n\t\t{\n\t\t\t\"Name\"\t\"ChatWheel\"\n\t\t\t\"Key\"\t\"MOUSE4\"\n\t\t}\n\t\t\"Console\"\n\t\t{\n\t\t\t\"Key\"\t\"\\\"\n\t\t}\n\t\t\"ChatWheelCare\"\n\t\t{\n\t\t\t\"Key\"\t\"X\"\n\t\t}\n\t\t\"HeroChatWheel\"\n\t\t{\n\t\t\t\"Key\"\t\"/\"\n\t\t}\n\t}\n}\n"
	if err := os.WriteFile(acc.KeybindsPath, []byte(lst), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, _ := Read(acc)
	if cfg.Keybinds.ChatWheel != "MOUSE4" || cfg.Keybinds.HeroChatWheel != "/" || cfg.Keybinds.ChatWheel2 != "" {
		t.Errorf("keybinds = %+v", cfg.Keybinds)
	}
}

func TestConsoleCommands(t *testing.T) {
	ex := BuildConsoleCommands(catalog.DefaultPhrases)
	if !strings.HasPrefix(ex.SingleLine, "chat_wheel_phrase_0 8; chat_wheel_phrase_1 1;") ||
		!strings.HasSuffix(ex.SingleLine, "chat_wheel_phrase_15 7; host_writeconfig") {
		t.Errorf("single = %s", ex.SingleLine)
	}
	if strings.Count(ex.MultiLine, "\n") != 17 || !strings.Contains(ex.CfgContent, "//") {
		t.Errorf("multi/cfg wrong")
	}
}

func TestPresets(t *testing.T) {
	dir := t.TempDir()
	items, _ := os.ReadFile("../../chat-wheel-items.json")
	layouts, _ := os.ReadFile("../../recommended-layouts.json")
	_, rec, err := catalog.Load(items, layouts)
	if err != nil {
		t.Fatal(err)
	}
	built, err := BuiltInPresets(rec)
	if err != nil || len(built) != 2 || !built[0].BuiltIn || !slices.Equal(built[1].Phrases, catalog.DefaultPhrases[:]) {
		t.Fatalf("builtins = %+v err=%v", built, err)
	}

	defSlice := append([]int(nil), catalog.DefaultPhrases[:]...)
	p := Preset{Name: "  Mine ", Phrases: append([]int(nil), defSlice...)}
	list, err := SaveUserPreset(dir, p)
	if err != nil || len(list) != 1 || list[0].Name != "Mine" {
		t.Fatalf("list=%+v err=%v", list, err)
	}
	p.Name = "mine"
	p.Phrases[0] = 12
	list, _ = SaveUserPreset(dir, p)
	if len(list) != 1 || list[0].Phrases[0] != 12 {
		t.Fatalf("replace failed: %+v", list)
	}
	if _, err := SaveUserPreset(dir, Preset{Name: "Recommended", Phrases: defSlice}); err != ErrReservedName {
		t.Errorf("reserved err = %v", err)
	}
	if _, err := SaveUserPreset(dir, Preset{Name: "  ", Phrases: defSlice}); err == nil {
		t.Error("empty name accepted")
	}
	list, err = DeleteUserPreset(dir, "MINE")
	if err != nil || len(list) != 0 {
		t.Fatalf("delete: %+v %v", list, err)
	}
}

func TestPresetJSONRoundTripAndValidation(t *testing.T) {
	p := Preset{Name: "share", Phrases: append([]int(nil), catalog.DefaultPhrases[:]...)}
	data, err := MarshalPresetJSON(p)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParsePresetJSON(data)
	if err != nil || got.Name != "share" || !slices.Equal(got.Phrases, p.Phrases) {
		t.Fatalf("got=%+v err=%v", got, err)
	}
	for _, bad := range []string{
		`{}`, `not json`,
		`{"schemaVersion":1,"name":"x","phrases":[1,2,3]}`,
		`{"schemaVersion":2,"name":"x","phrases":[8,1,2,3,4,5,6,7,8,1,2,3,4,5,6,7]}`,
		`{"schemaVersion":1,"name":"","phrases":[8,1,2,3,4,5,6,7,8,1,2,3,4,5,6,7]}`,
		`{"schemaVersion":1,"name":"x","phrases":[8,1,2,3,4,5,6,7,8,1,2,3,4,5,6,-7]}`,
	} {
		if _, err := ParsePresetJSON([]byte(bad)); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
}

func TestRemoteConvarsFallbackInReadAndApply(t *testing.T) {
	acc, backups := newAccount(t, "")
	acc.RemoteConvarsPath = filepath.Join(filepath.Dir(acc.KeybindsPath), "remote", "user_convars.vcfg")
	if err := os.MkdirAll(filepath.Dir(acc.RemoteConvarsPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(acc.RemoteConvarsPath, []byte(baseVcfg), 0o644); err != nil {
		t.Fatal(err)
	}

	cfg, err := Read(acc)
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !cfg.Exists || cfg.Phrases[0] != 0 || cfg.Phrases[3] != 120001 {
		t.Fatalf("unexpected remote cfg: %+v", cfg)
	}

	d := cfg.Phrases
	d[3] = 21
	res, err := Apply(acc, d, false, backups)
	if err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if res.Skipped || res.BackupID == "" || res.TargetPath != acc.LocalConvarsPath {
		t.Fatalf("res = %+v", res)
	}
	out, err := os.ReadFile(acc.LocalConvarsPath)
	if err != nil {
		t.Fatalf("ReadFile local: %v", err)
	}
	text := string(out)
	for _, want := range []string{
		"\"chat_sound\"\t\t\"true\"",
		"\"zoom_sensitivity_ratio\"\t\t\"1.000000\"",
		"\"chat_wheel_phrase_3\"\t\t\"21\"",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("missing %q in:\n%s", want, text)
		}
	}
	bk, err := os.ReadFile(filepath.Join(backups, acc.AccountID, res.BackupID))
	if err != nil || string(bk) != baseVcfg {
		t.Errorf("backup mismatch: err=%v", err)
	}
}

func TestRestoreRejectsEmptyTargetAndCorruptBackup(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	cur, _ := Read(acc)
	d := cur.Phrases
	d[0] = 12
	res, err := Apply(acc, d, false, backups)
	if err != nil {
		t.Fatal(err)
	}

	noLocal := acc
	noLocal.LocalConvarsPath = ""
	if err := RestoreBackup(backups, noLocal, res.BackupID); err == nil {
		t.Error("expected error when LocalConvarsPath is empty")
	}

	corruptID := "user_convars_0_slot0.20240101-000000-000000000.vcfg"
	corruptPath := filepath.Join(backups, acc.AccountID, corruptID)
	if err := os.WriteFile(corruptPath, []byte("\"config\" { \"unterminated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup(backups, acc, corruptID); err == nil {
		t.Error("expected error for corrupt backup VDF")
	}
	after, err := Read(acc)
	if err != nil || after.Phrases[0] != 12 {
		t.Fatalf("corrupt restore modified local file: cfg=%+v err=%v", after, err)
	}
}

func TestLoadUserPresetsCorruptJSON(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, presetsFile), []byte("{corrupt"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadUserPresets(dir); err == nil {
		t.Fatal("expected error on corrupt presets.json")
	}
}

func TestKeybindsCaseInsensitiveDuplicatesAndUnbind(t *testing.T) {
	acc, _ := newAccount(t, baseVcfg)
	lst := "\"Keys\"\n{\n\t\"Bindings\"\n\t{\n\t\t\"ChatWheel\"\n\t\t{\n\t\t\t\"Key\"\t\"Y\"\n\t\t}\n\t\t\"ChatWheel2\"\n\t\t{\n\t\t\t\"Key\"\t\"MOUSE5\"\n\t\t}\n\t\t\"chatwheel\"\n\t\t{\n\t\t\t\"Key\"\t\"U\"\n\t\t}\n\t\t\"ChatWheel2\"\n\t\t{\n\t\t\t\"Key\"\t\"\"\n\t\t}\n\t}\n}\n"
	if err := os.WriteFile(acc.KeybindsPath, []byte(lst), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Read(acc)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Keybinds.ChatWheel != "U" {
		t.Errorf("ChatWheel = %q, want %q", cfg.Keybinds.ChatWheel, "U")
	}
	if cfg.Keybinds.ChatWheel2 != "" {
		t.Errorf("ChatWheel2 = %q, want empty string (unbound)", cfg.Keybinds.ChatWheel2)
	}
}

func TestConvarCaseVariantReadAndApplyNoDuplicate(t *testing.T) {
	vcfg := "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"chat_sound\"\t\t\"true\"\n\t\t\"Chat_Wheel_Phrase_0\"\t\t\"42\"\n\t}\n}\n"
	acc, backups := newAccount(t, vcfg)

	cfg, err := Read(acc)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Phrases[0] != 42 {
		t.Fatalf("Phrases[0] = %d, want 42", cfg.Phrases[0])
	}

	d := cfg.Phrases
	d[0] = 99
	if _, err := Apply(acc, d, false, backups); err != nil {
		t.Fatal(err)
	}
	out, err := os.ReadFile(acc.LocalConvarsPath)
	if err != nil {
		t.Fatal(err)
	}
	if count := strings.Count(strings.ToLower(string(out)), "chat_wheel_phrase_0"); count != 1 {
		t.Fatalf("expected 1 chat_wheel_phrase_0 key, got %d in:\n%s", count, string(out))
	}
	updated, err := Read(acc)
	if err != nil || updated.Phrases[0] != 99 {
		t.Fatalf("updated Phrases[0] = %d, err = %v", updated.Phrases[0], err)
	}
}

func TestMarshalPresetJSONValidation(t *testing.T) {
	defSlice := append([]int(nil), catalog.DefaultPhrases[:]...)
	badPhrases := append([]int(nil), defSlice...)
	badPhrases[0] = -1

	cases := []struct {
		name   string
		preset Preset
	}{
		{"negative phrase", Preset{Name: "valid", Phrases: badPhrases}},
		{"short phrases", Preset{Name: "valid", Phrases: []int{1, 2, 3}}},
		{"empty name", Preset{Name: "", Phrases: defSlice}},
		{"whitespace name", Preset{Name: "   ", Phrases: defSlice}},
		{"reserved recommended", Preset{Name: "recommended", Phrases: defSlice}},
		{"reserved default", Preset{Name: "Default", Phrases: defSlice}},
	}
	for _, tc := range cases {
		if _, err := MarshalPresetJSON(tc.preset); err == nil {
			t.Errorf("%s: expected error from MarshalPresetJSON", tc.name)
		}
	}
}

func TestRestorePropagatesNonNotExistReadError(t *testing.T) {
	acc, backups := newAccount(t, baseVcfg)
	d := catalog.DefaultPhrases
	d[0] = 12
	res, err := Apply(acc, d, false, backups)
	if err != nil {
		t.Fatal(err)
	}
	// Replace LocalConvarsPath with a directory so os.ReadFile fails with EISDIR (not ErrNotExist).
	if err := os.Remove(acc.LocalConvarsPath); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(acc.LocalConvarsPath, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := RestoreBackup(backups, acc, res.BackupID); err == nil {
		t.Fatal("expected error when LocalConvarsPath is unreadable directory")
	}
}
