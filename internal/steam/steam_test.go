package steam

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func fixture(t *testing.T) (root, lib string) {
	t.Helper()
	base := t.TempDir()
	root = filepath.Join(base, "Steam")
	lib = filepath.Join(base, "Library")
	write(t, filepath.Join(root, "config", "loginusers.vdf"), `"users"
{
	"76561198117896340"
	{
		"AccountName"	"alice"
		"PersonaName"	"Alice"
		"MostRecent"	"1"
		"Timestamp"	"1700000000"
	}
	"76561198000000001"
	{
		"AccountName"	"bob"
		"PersonaName"	"Bob"
		"MostRecent"	"0"
		"Timestamp"	"1800000000"
	}
}
`)
	write(t, filepath.Join(root, "steamapps", "libraryfolders.vdf"), `"libraryfolders"
{
	"0"
	{
		"path"	"`+filepath.ToSlash(root)+`"
		"apps"	{ "730" "1" }
	}
	"1"
	{
		"path"	"`+filepath.ToSlash(lib)+`"
		"apps"	{ "570" "1" }
	}
}
`)
	// Alice has Dota config, Bob has an empty userdata dir, 999 is unknown but has 570 dir.
	write(t, filepath.Join(root, "userdata", "157630612", "570", "local", "cfg", convarsFile), "x")
	write(t, filepath.Join(root, "userdata", "39734273", "config", "x"), "x")
	write(t, filepath.Join(root, "userdata", "999", "570", "remote", "user_convars.vcfg"), "x")
	write(t, filepath.Join(root, "userdata", "0", "x"), "x")
	write(t, filepath.Join(root, "userdata", "stray"), "x")
	if err := os.MkdirAll(filepath.Join(lib, "steamapps", "common", "dota 2 beta", "game", "dota", "cfg"), 0o755); err != nil {
		t.Fatal(err)
	}
	return root, lib
}

func TestAccountIDConversion(t *testing.T) {
	got, err := AccountIDFromSteamID64("76561198117896340")
	if err != nil || got != "157630612" {
		t.Fatalf("got %q, %v", got, err)
	}
	if _, err := AccountIDFromSteamID64("123"); err == nil {
		t.Fatal("expected range error")
	}
	if _, err := AccountIDFromSteamID64("abc"); err == nil {
		t.Fatal("expected parse error")
	}
}

func TestScanAccountsAndOrdering(t *testing.T) {
	root, lib := fixture(t)
	env, err := ScanSteamPath(root)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, a := range env.Accounts {
		ids = append(ids, a.AccountID)
	}
	// Dota-config accounts first (Alice, then unknown 999 by id), then Bob.
	want := []string{"157630612", "999", "39734273"}
	if len(ids) != len(want) {
		t.Fatalf("accounts = %v", ids)
	}
	for i := range want {
		if ids[i] != want[i] {
			t.Fatalf("accounts = %v, want %v", ids, want)
		}
	}
	if env.Accounts[0].PersonaName != "Alice" || !env.Accounts[0].HasDotaConfig {
		t.Errorf("alice = %+v", env.Accounts[0])
	}
	if env.Accounts[1].PersonaName != "Steam 999" {
		t.Errorf("fallback name = %q", env.Accounts[1].PersonaName)
	}
	if !env.GameCfgAvailable || env.GameCfgDir != filepath.Join(lib, "steamapps", "common", "dota 2 beta", "game", "dota", "cfg") {
		t.Errorf("game cfg = %q", env.GameCfgDir)
	}
}

func TestScanFromSubfolders(t *testing.T) {
	root, _ := fixture(t)
	for _, in := range []string{
		filepath.Join(root, "userdata"),
		filepath.Join(root, "userdata", "157630612"),
		filepath.Join(root, "userdata", "157630612", "570"),
	} {
		env, err := ScanSteamPath(in)
		if err != nil || env.SteamRoot != root {
			t.Errorf("%s: root=%v err=%v", in, env, err)
		}
	}
	if _, err := ScanSteamPath(t.TempDir()); err == nil {
		t.Error("expected error for non-steam dir")
	}
}

func TestUnmountedLibraryIsGraceful(t *testing.T) {
	root, lib := fixture(t)
	if err := os.RemoveAll(lib); err != nil {
		t.Fatal(err)
	}
	env, err := ScanSteamPath(root)
	if err != nil {
		t.Fatal(err)
	}
	if env.GameCfgAvailable || env.GameCfgDir != "" || len(env.Accounts) == 0 {
		t.Errorf("env = %+v", env)
	}
}

func TestLegacyFlatLibraryFormat(t *testing.T) {
	root, lib := fixture(t)
	write(t, filepath.Join(root, "steamapps", "libraryfolders.vdf"), `"LibraryFolders"
{
	"TimeNextStatsReport"	"1"
	"1"	"`+filepath.ToSlash(lib)+`"
}
`)
	env, _ := ScanSteamPath(root)
	if !env.GameCfgAvailable {
		t.Error("legacy format not handled")
	}
}

func evalPath(t *testing.T, p string) string {
	t.Helper()
	r, err := filepath.EvalSymlinks(p)
	if err != nil {
		t.Fatalf("EvalSymlinks(%q): %v", p, err)
	}
	return r
}

func TestScanDeepSubfolder(t *testing.T) {
	root, _ := fixture(t)
	deep := filepath.Join(root, "userdata", "157630612", "570", "local", "cfg")
	env, err := ScanSteamPath(deep)
	if err != nil {
		t.Fatalf("ScanSteamPath(%q): %v", deep, err)
	}
	if env.SteamRoot != root {
		t.Fatalf("SteamRoot = %q, want %q", env.SteamRoot, root)
	}
}

func TestScanRelativePaths(t *testing.T) {
	root, _ := fixture(t)

	t.Chdir(filepath.Dir(root))
	relEnv, err := ScanSteamPath(filepath.Join("Steam", "userdata"))
	if err != nil {
		t.Fatalf("ScanSteamPath(relative Steam/userdata): %v", err)
	}
	if !filepath.IsAbs(relEnv.SteamRoot) {
		t.Errorf("SteamRoot %q should be absolute", relEnv.SteamRoot)
	}
	if evalPath(t, relEnv.SteamRoot) != evalPath(t, root) {
		t.Fatalf("SteamRoot = %q, want %q", relEnv.SteamRoot, root)
	}

	t.Chdir(filepath.Join(root, "userdata"))
	dotEnv, err := ScanSteamPath(".")
	if err != nil {
		t.Fatalf("ScanSteamPath(\".\"): %v", err)
	}
	if !filepath.IsAbs(dotEnv.SteamRoot) {
		t.Errorf("SteamRoot %q should be absolute", dotEnv.SteamRoot)
	}
	if evalPath(t, dotEnv.SteamRoot) != evalPath(t, root) {
		t.Fatalf("SteamRoot = %q, want %q", dotEnv.SteamRoot, root)
	}
}

func TestScanRejectsSecondarySteamappsLibrary(t *testing.T) {
	_, lib := fixture(t)
	if _, err := ScanSteamPath(lib); err == nil {
		t.Fatalf("expected error for steamapps-only library %q", lib)
	}
}

func TestScanSymlinkedUserdata(t *testing.T) {
	root, _ := fixture(t)

	target := filepath.Join(t.TempDir(), "linked-acc")
	write(t, filepath.Join(target, "570", "local", "cfg", convarsFile), "x")
	linkPath := filepath.Join(root, "userdata", "777777")
	if err := os.Symlink(target, linkPath); err != nil {
		t.Skipf("symlinks unavailable: %v", err)
	}

	env, err := ScanSteamPath(root)
	if err != nil {
		t.Fatalf("ScanSteamPath: %v", err)
	}
	for _, a := range env.Accounts {
		if a.AccountID == "777777" {
			if !a.HasDotaConfig {
				t.Errorf("linked account missing HasDotaConfig: %+v", a)
			}
			return
		}
	}
	t.Fatalf("symlinked userdata account 777777 not discovered in %+v", env.Accounts)
}

func TestScanIgnoresAccountIDOverflow(t *testing.T) {
	root, _ := fixture(t)
	// 42949672960 = 10 << 32 (exceeds 32-bit Steam AccountID range).
	write(t, filepath.Join(root, "userdata", "42949672960", "570", "local", "cfg", convarsFile), "x")

	env, err := ScanSteamPath(root)
	if err != nil {
		t.Fatalf("ScanSteamPath: %v", err)
	}
	for _, a := range env.Accounts {
		if a.AccountID == "42949672960" {
			t.Fatalf("32-bit overflow account ID should be ignored: %+v", a)
		}
	}
}

func TestFindGameCfgDirReadsBothLibraryFiles(t *testing.T) {
	root, _ := fixture(t)
	lib2 := filepath.Join(t.TempDir(), "Library2")
	cfgDir2 := filepath.Join(lib2, "steamapps", "common", "dota 2 beta", "game", "dota", "cfg")
	if err := os.MkdirAll(cfgDir2, 0o755); err != nil {
		t.Fatal(err)
	}
	// Stale steamapps/libraryfolders.vdf points to non-existent lib; config/libraryfolders.vdf has lib2.
	write(t, filepath.Join(root, "steamapps", "libraryfolders.vdf"), `"libraryfolders"
{
	"0"
	{
		"path"	"`+filepath.ToSlash(filepath.Join(t.TempDir(), "missing"))+`"
		"apps"	{ "730" "1" }
	}
}
`)
	write(t, filepath.Join(root, "config", "libraryfolders.vdf"), `"libraryfolders"
{
	"0"
	{
		"path"	"`+filepath.ToSlash(lib2)+`"
		"apps"	{ "570" "1" }
	}
}
`)
	env, err := ScanSteamPath(root)
	if err != nil {
		t.Fatal(err)
	}
	if !env.GameCfgAvailable || env.GameCfgDir != cfgDir2 {
		t.Fatalf("GameCfgDir = %q (available=%v), want %q", env.GameCfgDir, env.GameCfgAvailable, cfgDir2)
	}
}
