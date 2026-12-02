package main

import (
	"context"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"

	"dota2-chat-wheel-quick-config/internal/catalog"
	"dota2-chat-wheel-quick-config/internal/config"
)

var testPhrases = []int{21, 1, 2, 3, 4, 5, 6, 7, 0, 8, 9, 10, 11, 12, 13, 14}

const fixtureConvarsVcfg = "\"config\"\n{\n\t\"convars\"\n\t{\n\t\t\"chat_sound\"\t\t\"true\"\n\t\t\"chat_wheel_emoticon_3\"\t\t\"1234\"\n\t\t\"chat_wheel_phrase_0\"\t\t\"0\"\n\t\t\"chat_wheel_phrase_3\"\t\t\"120001\"\n\t}\n}\n"

func writeFixtureFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func createSteamFixture(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "Steam")
	writeFixtureFile(t, filepath.Join(root, "config", "loginusers.vdf"), `"users"
{
	"76561198117896340"
	{
		"AccountName"	"alice"
		"PersonaName"	"Alice"
		"MostRecent"	"1"
		"Timestamp"	"1700000000"
	}
}
`)
	writeFixtureFile(t, filepath.Join(root, "userdata", "157630612", "570", "local", "cfg", "user_convars_0_slot0.vcfg"), fixtureConvarsVcfg)
	return root
}

func newTestApp(t *testing.T) *App {
	t.Helper()
	app, err := NewApp()
	if err != nil {
		t.Fatalf("NewApp() error = %v", err)
	}
	app.appDataDir = t.TempDir()
	return app
}

func TestNewAppLoadsCatalogAndPresets(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newTestApp(t)

	data, err := app.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap() error = %v", err)
	}
	if len(data.Categories) != 8 {
		t.Errorf("categories = %d, want 8", len(data.Categories))
	}
	totalItems := 0
	for _, cat := range data.Categories {
		totalItems += len(cat.Items)
	}
	if totalItems != 87 {
		t.Errorf("total items = %d, want 87", totalItems)
	}
	if len(data.Directions) != 8 {
		t.Errorf("directions = %d, want 8", len(data.Directions))
	}
	if len(data.AltClickPings) != 4 {
		t.Errorf("altClickPings = %d, want 4", len(data.AltClickPings))
	}
	if len(data.Presets) < 2 {
		t.Fatalf("presets = %d, want >= 2", len(data.Presets))
	}
	builtInCount := 0
	for _, p := range data.Presets {
		if p.BuiltIn {
			builtInCount++
		}
	}
	if builtInCount < 2 {
		t.Errorf("builtIn presets = %d, want >= 2", builtInCount)
	}
	if data.BackupDir != filepath.Join(app.appDataDir, "backups") {
		t.Errorf("backupDir = %q, want %q", data.BackupDir, filepath.Join(app.appDataDir, "backups"))
	}
}

func TestStartupBootstrapAndRescanRace(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	for iter := 0; iter < 10; iter++ {
		app := newTestApp(t)
		fixtureRoot := createSteamFixture(t)

		start := make(chan struct{})
		var wg sync.WaitGroup
		wg.Add(3)

		var (
			bootData *BootstrapData
			bootErr  error
			scanErr  error
		)

		go func() {
			defer wg.Done()
			<-start
			app.startup(context.Background())
		}()

		go func() {
			defer wg.Done()
			<-start
			bootData, bootErr = app.Bootstrap()
		}()

		var rescanEnvSteamRoot string
		go func() {
			defer wg.Done()
			<-start
			env, err := app.RescanSteam(fixtureRoot)
			scanErr = err
			if env != nil {
				rescanEnvSteamRoot = env.SteamRoot
			}
		}()

		close(start)
		wg.Wait()

		if bootErr != nil {
			t.Fatalf("iter %d: Bootstrap() error = %v", iter, bootErr)
		}
		if bootData == nil || bootData.Steam == nil {
			t.Fatalf("iter %d: Bootstrap() returned nil Steam", iter)
		}
		if bootData.Steam.Accounts == nil || bootData.Steam.DetectedRoots == nil {
			t.Fatalf("iter %d: Bootstrap() Steam slices should be non-nil: %+v", iter, bootData.Steam)
		}
		if len(bootData.Categories) != 8 {
			t.Fatalf("iter %d: categories = %d, want 8", iter, len(bootData.Categories))
		}
		if scanErr != nil {
			t.Fatalf("iter %d: RescanSteam() error = %v", iter, scanErr)
		}
		if rescanEnvSteamRoot != fixtureRoot {
			t.Fatalf("iter %d: RescanSteam() root = %q, want %q", iter, rescanEnvSteamRoot, fixtureRoot)
		}

		// Manual RescanSteam(fixtureRoot) must not be clobbered by initial startup() discovery.
		finalEnv := app.env()
		if finalEnv.SteamRoot != fixtureRoot {
			t.Fatalf("iter %d: final SteamRoot = %q, want %q (startup clobbered RescanSteam)", iter, finalEnv.SteamRoot, fixtureRoot)
		}
		if len(finalEnv.Accounts) != 1 || finalEnv.Accounts[0].AccountID != "157630612" {
			t.Fatalf("iter %d: final Accounts = %+v, want account 157630612", iter, finalEnv.Accounts)
		}
	}
}

func TestAppEndToEndAccountLifecycle(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newTestApp(t)
	fixtureRoot := createSteamFixture(t)

	env, err := app.RescanSteam(fixtureRoot)
	if err != nil {
		t.Fatalf("RescanSteam() error = %v", err)
	}
	if len(env.Accounts) != 1 || env.Accounts[0].AccountID != "157630612" {
		t.Fatalf("accounts = %+v", env.Accounts)
	}

	const accountID = "157630612"
	const unknownID = "999999999"

	cfg, err := app.LoadAccount(accountID)
	if err != nil {
		t.Fatalf("LoadAccount() error = %v", err)
	}
	if !cfg.Exists || cfg.Phrases[0] != 0 || cfg.Phrases[3] != 120001 || cfg.Emoticons[3] != 1234 {
		t.Fatalf("unexpected initial cfg: %+v", cfg)
	}
	if _, err := app.LoadAccount(unknownID); err == nil {
		t.Error("LoadAccount(unknown) expected error, got nil")
	}

	desired := append([]int(nil), cfg.Phrases[:]...)
	desired[3] = 21
	desired[5] = 80

	preview, err := app.PreviewApply(accountID, desired, true)
	if err != nil {
		t.Fatalf("PreviewApply() error = %v", err)
	}
	if len(preview.Diffs) != 2 || preview.TargetPath == "" {
		t.Fatalf("preview = %+v", preview)
	}
	if _, err := app.PreviewApply(unknownID, desired, true); err == nil {
		t.Error("PreviewApply(unknown) expected error, got nil")
	}

	res, err := app.ApplyConfig(accountID, desired, true)
	if err != nil {
		t.Fatalf("ApplyConfig() error = %v", err)
	}
	if res.Skipped || len(res.Changed) != 2 || res.BackupID == "" {
		t.Fatalf("ApplyConfig() result = %+v", res)
	}
	if _, err := app.ApplyConfig(unknownID, desired, true); err == nil {
		t.Error("ApplyConfig(unknown) expected error, got nil")
	}

	afterApply, err := app.LoadAccount(accountID)
	if err != nil {
		t.Fatalf("LoadAccount() after apply error = %v", err)
	}
	if afterApply.Phrases[3] != 21 || afterApply.Phrases[5] != 80 || afterApply.Emoticons[3] != 0 {
		t.Fatalf("afterApply = %+v", afterApply)
	}

	backups, err := app.ListBackups(accountID)
	if err != nil {
		t.Fatalf("ListBackups() error = %v", err)
	}
	if len(backups) != 1 || backups[0].ID != res.BackupID {
		t.Fatalf("backups = %+v, want [%s]", backups, res.BackupID)
	}
	if _, err := app.ListBackups(unknownID); err == nil {
		t.Error("ListBackups(unknown) expected error, got nil")
	}

	restored, err := app.RestoreBackup(accountID, backups[0].ID)
	if err != nil {
		t.Fatalf("RestoreBackup() error = %v", err)
	}
	if restored.Phrases[3] != 120001 || restored.Emoticons[3] != 1234 || restored.Phrases[5] != catalog.DefaultPhrases[5] {
		t.Fatalf("restored = %+v", restored)
	}
	if _, err := app.RestoreBackup(unknownID, backups[0].ID); err == nil {
		t.Error("RestoreBackup(unknown) expected error, got nil")
	}

	exp, err := app.GetFallbackExport(desired)
	if err != nil {
		t.Fatalf("GetFallbackExport() error = %v", err)
	}
	if !strings.Contains(exp.SingleLine, "chat_wheel_phrase_3 21") || exp.CfgContent == "" {
		t.Errorf("unexpected fallback export: %+v", exp)
	}

	// Boundary validation rejects wrong slice length and negative phrase IDs.
	for _, bad := range [][]int{{1, 2, 3}, append(append([]int(nil), desired[:15]...), -1)} {
		if _, err := app.PreviewApply(accountID, bad, false); err == nil {
			t.Errorf("PreviewApply accepted invalid phrases %v", bad)
		}
		if _, err := app.ApplyConfig(accountID, bad, false); err == nil {
			t.Errorf("ApplyConfig accepted invalid phrases %v", bad)
		}
		if _, err := app.GetFallbackExport(bad); err == nil {
			t.Errorf("GetFallbackExport accepted invalid phrases %v", bad)
		}
		if _, err := app.SaveCfgFile(bad, true); err == nil {
			t.Errorf("SaveCfgFile accepted invalid phrases %v", bad)
		}
	}
}

func TestAppPresetsAndCorruptPresetsFile(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	app := newTestApp(t)

	saved, err := app.SaveUserPreset(config.Preset{Name: "Custom Support", Phrases: testPhrases})
	if err != nil {
		t.Fatalf("SaveUserPreset() error = %v", err)
	}
	found := false
	for _, p := range saved {
		if p.Name == "Custom Support" && !p.BuiltIn && slices.Equal(p.Phrases, testPhrases) {
			found = true
		}
	}
	if !found {
		t.Fatalf("saved preset not found in %+v", saved)
	}

	// Verify persistence across a new App sharing the same appDataDir.
	app2 := newTestApp(t)
	app2.appDataDir = app.appDataDir
	boot2, err := app2.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap() after save error = %v", err)
	}
	found = false
	for _, p := range boot2.Presets {
		if p.Name == "Custom Support" && slices.Equal(p.Phrases, testPhrases) {
			found = true
		}
	}
	if !found {
		t.Fatalf("persisted preset not found in Bootstrap(): %+v", boot2.Presets)
	}

	afterDel, err := app.DeleteUserPreset("Custom Support")
	if err != nil {
		t.Fatalf("DeleteUserPreset() error = %v", err)
	}
	for _, p := range afterDel {
		if p.Name == "Custom Support" {
			t.Fatalf("preset should have been deleted: %+v", afterDel)
		}
	}

	// Malformed presets.json must degrade gracefully rather than failing Bootstrap().
	corruptPath := filepath.Join(app.appDataDir, "presets.json")
	if err := os.WriteFile(corruptPath, []byte("{not valid json"), 0o644); err != nil {
		t.Fatal(err)
	}
	bootCorrupt, err := app.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap() with corrupt presets.json failed: %v", err)
	}
	if len(bootCorrupt.Presets) < 2 {
		t.Fatalf("Bootstrap() presets = %d, want >= 2 built-in presets", len(bootCorrupt.Presets))
	}
}
