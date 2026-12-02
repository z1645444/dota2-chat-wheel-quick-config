// Package steam discovers the local Steam installation, its accounts and the
// Dota 2 configuration files that belong to each of them.
package steam

import (
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"

	"dota2-chat-wheel-quick-config/internal/vdf"
)

const (
	// steamID64Base is the SteamID64 of account ID 0 (individual, public universe).
	steamID64Base uint64 = 76561197960265728
	dotaAppID            = "570"
	convarsFile          = "user_convars_0_slot0.vcfg"
)

type Account struct {
	AccountID         string `json:"accountId"`
	SteamID64         string `json:"steamId64"`
	PersonaName       string `json:"personaName"`
	AccountName       string `json:"accountName"`
	MostRecent        bool   `json:"mostRecent"`
	Timestamp         int64  `json:"timestamp"`
	HasDotaConfig     bool   `json:"hasDotaConfig"`
	LocalConvarsPath  string `json:"localConvarsPath"`
	RemoteConvarsPath string `json:"remoteConvarsPath"`
	KeybindsPath      string `json:"keybindsPath"`
	ConfigDir         string `json:"configDir"`
}

type Environment struct {
	SteamRoot        string    `json:"steamRoot"`
	DetectedRoots    []string  `json:"detectedRoots"`
	Accounts         []Account `json:"accounts"`
	GameCfgDir       string    `json:"gameCfgDir"`
	GameCfgAvailable bool      `json:"gameCfgAvailable"`
}

// AccountIDFromSteamID64 converts a SteamID64 into the numeric userdata folder name.
func AccountIDFromSteamID64(id64 string) (string, error) {
	n, err := strconv.ParseUint(id64, 10, 64)
	if err != nil {
		return "", err
	}
	if n < steamID64Base {
		return "", errors.New("steam: SteamID64 below individual account range")
	}
	return strconv.FormatUint(n-steamID64Base, 10), nil
}

func steamID64FromAccountID(id string) string {
	n, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return ""
	}
	return strconv.FormatUint(n+steamID64Base, 10)
}

func isDir(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.IsDir()
}

func isFile(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

func isSteamRoot(p string) bool {
	return isDir(filepath.Join(p, "userdata")) ||
		isFile(filepath.Join(p, "config", "loginusers.vdf"))
}

// normalizeRoot walks up from a user-picked folder (Steam root, userdata,
// userdata/<id>, userdata/<id>/570, or deeper cfg folders) to the Steam root.
func normalizeRoot(input string) (string, bool) {
	if input == "" {
		return "", false
	}
	p, err := filepath.Abs(input)
	if err != nil {
		p = filepath.Clean(input)
	}
	for i := 0; i < 8; i++ {
		if isSteamRoot(p) {
			return p, true
		}
		parent := filepath.Dir(p)
		if parent == p {
			break
		}
		p = parent
	}
	return "", false
}

func rootKey(p string) string {
	if runtime.GOOS == "windows" {
		return strings.ToLower(p)
	}
	return p
}

// Discover probes the platform's well-known Steam locations.
func Discover() *Environment {
	var roots []string
	seen := map[string]bool{}
	for _, c := range candidateRoots() {
		if c == "" || !isDir(c) {
			continue
		}
		real := c
		if r, err := filepath.EvalSymlinks(c); err == nil {
			real = r
		}
		real = filepath.Clean(real)
		key := rootKey(real)
		if seen[key] || !isSteamRoot(real) {
			continue
		}
		seen[key] = true
		roots = append(roots, real)
	}
	if len(roots) == 0 {
		return &Environment{DetectedRoots: []string{}, Accounts: []Account{}}
	}

	var best *Environment
	bestDota := -1
	bestTotal := -1
	for _, r := range roots {
		env, err := ScanSteamPath(r)
		if err != nil {
			continue
		}
		dotaCount := 0
		for _, acc := range env.Accounts {
			if acc.HasDotaConfig {
				dotaCount++
			}
		}
		total := len(env.Accounts)
		if best == nil || dotaCount > bestDota || (dotaCount == bestDota && total > bestTotal) {
			best = env
			bestDota = dotaCount
			bestTotal = total
		}
	}
	if best == nil {
		return &Environment{DetectedRoots: roots, Accounts: []Account{}}
	}
	best.DetectedRoots = roots
	return best
}

// ScanSteamPath scans a Steam root (or any folder beneath it) for accounts.
func ScanSteamPath(input string) (*Environment, error) {
	root, ok := normalizeRoot(input)
	if !ok {
		return nil, errors.New("steam: not a Steam directory: " + input)
	}
	env := &Environment{SteamRoot: root, DetectedRoots: []string{root}, Accounts: []Account{}}

	logins := readLoginUsers(root)
	entries, _ := os.ReadDir(filepath.Join(root, "userdata"))
	for _, e := range entries {
		id := e.Name()
		if id == "0" || !isDir(filepath.Join(root, "userdata", id)) {
			continue
		}
		if n, err := strconv.ParseUint(id, 10, 32); err != nil || n == 0 {
			continue
		}
		dotaDir := filepath.Join(root, "userdata", id, dotaAppID)
		acc := Account{
			AccountID:         id,
			SteamID64:         steamID64FromAccountID(id),
			LocalConvarsPath:  filepath.Join(dotaDir, "local", "cfg", convarsFile),
			RemoteConvarsPath: filepath.Join(dotaDir, "remote", "user_convars.vcfg"),
			KeybindsPath:      filepath.Join(dotaDir, "remote", "cfg", "dotakeys_personal.lst"),
			ConfigDir:         filepath.Join(dotaDir, "local", "cfg"),
		}
		acc.HasDotaConfig = isFile(acc.LocalConvarsPath) || isFile(acc.RemoteConvarsPath)
		info, known := logins[id]
		if !known && !isDir(dotaDir) {
			continue
		}
		if known {
			acc.PersonaName, acc.AccountName = info.PersonaName, info.AccountName
			acc.MostRecent, acc.Timestamp = info.MostRecent, info.Timestamp
		}
		if acc.PersonaName == "" {
			acc.PersonaName = "Steam " + id
		}
		env.Accounts = append(env.Accounts, acc)
	}
	sort.SliceStable(env.Accounts, func(i, j int) bool {
		a, b := env.Accounts[i], env.Accounts[j]
		if a.HasDotaConfig != b.HasDotaConfig {
			return a.HasDotaConfig
		}
		if a.MostRecent != b.MostRecent {
			return a.MostRecent
		}
		if a.Timestamp != b.Timestamp {
			return a.Timestamp > b.Timestamp
		}
		return a.AccountID < b.AccountID
	})

	env.GameCfgDir = findGameCfgDir(root)
	env.GameCfgAvailable = env.GameCfgDir != ""
	return env, nil
}

type loginInfo struct {
	PersonaName string
	AccountName string
	MostRecent  bool
	Timestamp   int64
}

func readLoginUsers(root string) map[string]loginInfo {
	out := map[string]loginInfo{}
	data, err := os.ReadFile(filepath.Join(root, "config", "loginusers.vdf"))
	if err != nil {
		return out
	}
	doc, err := vdf.Parse(data)
	if err != nil {
		return out
	}
	users := doc.FindChildFold("users")
	if users == nil {
		return out
	}
	for _, u := range users.Children {
		if !u.IsBlock {
			continue
		}
		id, err := AccountIDFromSteamID64(u.Key)
		if err != nil {
			continue
		}
		ts, _ := strconv.ParseInt(u.ChildValue("Timestamp"), 10, 64)
		out[id] = loginInfo{
			PersonaName: u.ChildValue("PersonaName"),
			AccountName: u.ChildValue("AccountName"),
			MostRecent:  u.ChildValue("MostRecent") == "1",
			Timestamp:   ts,
		}
	}
	return out
}

func gameCfgIn(lib string) string {
	p := filepath.Join(lib, "steamapps", "common", "dota 2 beta", "game", "dota", "cfg")
	if isDir(p) {
		return p
	}
	return ""
}

// findGameCfgDir locates <library>/steamapps/common/dota 2 beta/game/dota/cfg.
// Libraries that list app 570 are tried first; unmounted libraries are skipped.
func findGameCfgDir(root string) string {
	var withApp, others []string
	for _, f := range []string{
		filepath.Join(root, "steamapps", "libraryfolders.vdf"),
		filepath.Join(root, "config", "libraryfolders.vdf"),
	} {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		doc, err := vdf.Parse(data)
		if err != nil {
			continue
		}
		folders := doc.FindChildFold("libraryfolders")
		if folders == nil {
			continue
		}
		for _, c := range folders.Children {
			if _, err := strconv.Atoi(c.Key); err != nil {
				continue
			}
			if !c.IsBlock { // legacy flat format: "1" "<path>"
				others = append(others, c.Value)
				continue
			}
			path := c.ChildValue("path")
			if path == "" {
				continue
			}
			if apps := c.FindChildFold("apps"); apps != nil && apps.FindChild(dotaAppID) != nil {
				withApp = append(withApp, path)
			} else {
				others = append(others, path)
			}
		}
	}
	for _, lib := range append(append(withApp, root), others...) {
		if p := gameCfgIn(lib); p != "" {
			return p
		}
	}
	return ""
}
