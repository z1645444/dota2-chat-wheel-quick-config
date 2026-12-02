package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	goruntime "runtime"
	"sync"

	wailsruntime "github.com/wailsapp/wails/v2/pkg/runtime"

	"dota2-chat-wheel-quick-config/internal/catalog"
	"dota2-chat-wheel-quick-config/internal/config"
	"dota2-chat-wheel-quick-config/internal/process"
	"dota2-chat-wheel-quick-config/internal/steam"
)

const (
	appDirName     = "dota2-chat-wheel-quick-config"
	maxImportBytes = 1 << 20
)

// appVersion is overridden at release build time via -ldflags "-X main.appVersion=...".
var appVersion = "0.1.0"

// ErrDotaRunning is returned (as its message) when a write is attempted while
// Dota 2 is running: the game rewrites its convars on exit and would discard
// the edit.
const ErrDotaRunning = "DOTA_RUNNING"

// App is the object bound to the frontend.
type App struct {
	catalog     *catalog.Catalog
	recommended *catalog.RecommendedLayout
	appDataDir  string

	mu             sync.RWMutex
	ctx            context.Context
	steamEnv       *steam.Environment
	steamEnvSet    bool
	startupStarted bool
	readyOnce      sync.Once
	discovered     chan struct{}

	ioMu sync.Mutex
}

type BootstrapData struct {
	Version       string                 `json:"version"`
	Categories    []catalog.Category     `json:"categories"`
	Directions    []string               `json:"directions"`
	AltClickPings []catalog.AltClickPing `json:"altClickPings"`
	Presets       []config.Preset        `json:"presets"`
	Steam         *steam.Environment     `json:"steam"`
	BackupDir     string                 `json:"backupDir"`
}

type ApplyPreview struct {
	Diffs       []config.SlotDiff `json:"diffs"`
	DotaRunning bool              `json:"dotaRunning"`
	TargetPath  string            `json:"targetPath"`
}

func NewApp() (*App, error) {
	cat, rec, err := catalog.Load(chatWheelItemsJSON, recommendedLayoutsJSON)
	if err != nil {
		return nil, err
	}
	base, err := os.UserConfigDir()
	if err != nil {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return nil, fmt.Errorf("resolve config directory: %w (home: %v)", err, homeErr)
		}
		base = filepath.Join(home, ".config")
	}
	return &App{
		catalog:     cat,
		recommended: rec,
		appDataDir:  filepath.Join(base, appDirName),
		discovered:  make(chan struct{}),
	}, nil
}

func (a *App) markDiscovered() {
	a.readyOnce.Do(func() {
		if a.discovered != nil {
			close(a.discovered)
		}
	})
}

func (a *App) startup(ctx context.Context) {
	a.mu.Lock()
	a.ctx = ctx
	a.startupStarted = true
	a.mu.Unlock()
	defer a.markDiscovered()

	env := steam.Discover()
	a.mu.Lock()
	if !a.steamEnvSet {
		a.steamEnv = env
	}
	a.mu.Unlock()
}

func (a *App) context() context.Context {
	a.mu.RLock()
	defer a.mu.RUnlock()
	return a.ctx
}

func (a *App) backupBase() string { return filepath.Join(a.appDataDir, "backups") }

func (a *App) env() *steam.Environment {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if a.steamEnv == nil {
		return &steam.Environment{DetectedRoots: []string{}, Accounts: []steam.Account{}}
	}
	return a.steamEnv
}

func (a *App) account(id string) (steam.Account, error) {
	for _, acc := range a.env().Accounts {
		if acc.AccountID == id {
			return acc, nil
		}
	}
	return steam.Account{}, fmt.Errorf("unknown Steam account %q", id)
}

func (a *App) allPresets(ignoreCorrupt bool) ([]config.Preset, error) {
	built, err := config.BuiltInPresets(a.recommended)
	if err != nil {
		return nil, err
	}
	user, err := config.LoadUserPresets(a.appDataDir)
	if err != nil {
		if !ignoreCorrupt {
			return nil, err
		}
		log.Printf("ignoring corrupt user presets in %s: %v", a.appDataDir, err)
		return built, nil
	}
	return append(built, user...), nil
}

// Bootstrap returns everything the UI needs on first paint.
func (a *App) Bootstrap() (*BootstrapData, error) {
	a.mu.RLock()
	started := a.startupStarted
	alreadySet := a.steamEnvSet
	hasEnv := a.steamEnv != nil
	discovered := a.discovered
	a.mu.RUnlock()

	if started {
		if discovered != nil {
			<-discovered
		}
	} else if !alreadySet && !hasEnv {
		env := steam.Discover()
		a.mu.Lock()
		if !a.steamEnvSet && a.steamEnv == nil {
			a.steamEnv = env
		}
		a.mu.Unlock()
	}

	a.ioMu.Lock()
	presets, err := a.allPresets(true)
	a.ioMu.Unlock()
	if err != nil {
		return nil, err
	}
	return &BootstrapData{
		Version:       appVersion,
		Categories:    a.catalog.Categories,
		Directions:    catalog.Directions[:],
		AltClickPings: a.recommended.AltClickPings,
		Presets:       presets,
		Steam:         a.env(),
		BackupDir:     a.backupBase(),
	}, nil
}

func (a *App) setEnv(env *steam.Environment) {
	a.mu.Lock()
	a.steamEnv = env
	a.steamEnvSet = true
	a.mu.Unlock()
}

// RescanSteam re-detects Steam, or scans customRoot when it is not empty.
func (a *App) RescanSteam(customRoot string) (*steam.Environment, error) {
	if customRoot == "" {
		env := steam.Discover()
		a.setEnv(env)
		return env, nil
	}
	env, err := steam.ScanSteamPath(customRoot)
	if err != nil {
		return nil, err
	}
	a.setEnv(env)
	return env, nil
}

// SelectSteamDirectory lets the user pick the Steam folder. A cancelled
// dialog returns (nil, nil) and keeps the current environment.
func (a *App) SelectSteamDirectory() (*steam.Environment, error) {
	dir, err := wailsruntime.OpenDirectoryDialog(a.context(), wailsruntime.OpenDialogOptions{Title: "Steam"})
	if err != nil {
		return nil, err
	}
	if dir == "" {
		return nil, nil
	}
	return a.RescanSteam(dir)
}

func toSlots(phrases []int) ([config.SlotCount]int, error) {
	var out [config.SlotCount]int
	if len(phrases) != config.SlotCount {
		return out, fmt.Errorf("expected %d phrases, got %d", config.SlotCount, len(phrases))
	}
	for i, id := range phrases {
		if id < 0 {
			return out, fmt.Errorf("slot %d: invalid phrase id %d", i, id)
		}
		out[i] = id
	}
	return out, nil
}

func (a *App) LoadAccount(accountID string) (*config.WheelConfig, error) {
	acc, err := a.account(accountID)
	if err != nil {
		return nil, err
	}
	return config.Read(acc)
}

func (a *App) CheckDotaRunning() bool { return process.IsDota2Running() }

func (a *App) PreviewApply(accountID string, phrases []int, clearEmoticons bool) (*ApplyPreview, error) {
	slots, err := toSlots(phrases)
	if err != nil {
		return nil, err
	}
	acc, err := a.account(accountID)
	if err != nil {
		return nil, err
	}
	diffs, err := config.Preview(acc, slots, clearEmoticons)
	if err != nil {
		return nil, err
	}
	return &ApplyPreview{Diffs: diffs, DotaRunning: process.IsDota2Running(), TargetPath: acc.LocalConvarsPath}, nil
}

func (a *App) ApplyConfig(accountID string, phrases []int, clearEmoticons bool) (*config.ApplyResult, error) {
	slots, err := toSlots(phrases)
	if err != nil {
		return nil, err
	}
	acc, err := a.account(accountID)
	if err != nil {
		return nil, err
	}
	a.ioMu.Lock()
	defer a.ioMu.Unlock()
	if process.IsDota2Running() {
		return nil, errors.New(ErrDotaRunning)
	}
	return config.Apply(acc, slots, clearEmoticons, a.backupBase())
}

func (a *App) ListBackups(accountID string) ([]config.BackupEntry, error) {
	if _, err := a.account(accountID); err != nil {
		return nil, err
	}
	return config.ListBackups(a.backupBase(), accountID)
}

func (a *App) RestoreBackup(accountID, backupID string) (*config.WheelConfig, error) {
	acc, err := a.account(accountID)
	if err != nil {
		return nil, err
	}
	a.ioMu.Lock()
	defer a.ioMu.Unlock()
	if process.IsDota2Running() {
		return nil, errors.New(ErrDotaRunning)
	}
	if err := config.RestoreBackup(a.backupBase(), acc, backupID); err != nil {
		return nil, err
	}
	return config.Read(acc)
}

func (a *App) GetFallbackExport(phrases []int) (config.FallbackExport, error) {
	slots, err := toSlots(phrases)
	if err != nil {
		return config.FallbackExport{}, err
	}
	return config.BuildConsoleCommands(slots), nil
}

// SaveCfgFile writes chatwheel_apply.cfg into the game's cfg folder
// (toGameDir) or to a user-chosen path. It returns "" when the dialog is cancelled.
func (a *App) SaveCfgFile(phrases []int, toGameDir bool) (string, error) {
	slots, err := toSlots(phrases)
	if err != nil {
		return "", err
	}
	content := config.BuildConsoleCommands(slots).CfgContent
	var path string
	if toGameDir {
		dir := a.env().GameCfgDir
		if dir == "" {
			return "", errors.New("Dota 2 cfg folder not found")
		}
		path = filepath.Join(dir, "chatwheel_apply.cfg")
	} else {
		p, err := wailsruntime.SaveFileDialog(a.context(), wailsruntime.SaveDialogOptions{
			DefaultFilename: "chatwheel_apply.cfg",
			Filters:         []wailsruntime.FileFilter{{DisplayName: "cfg (*.cfg)", Pattern: "*.cfg"}},
		})
		if err != nil || p == "" {
			return "", err
		}
		path = p
	}
	if err := config.AtomicWrite(path, []byte(content)); err != nil {
		return "", err
	}
	return path, nil
}

func (a *App) CopyText(text string) error {
	return wailsruntime.ClipboardSetText(a.context(), text)
}

func (a *App) SaveUserPreset(p config.Preset) ([]config.Preset, error) {
	a.ioMu.Lock()
	defer a.ioMu.Unlock()
	if _, err := config.SaveUserPreset(a.appDataDir, p); err != nil {
		return nil, err
	}
	return a.allPresets(false)
}

func (a *App) DeleteUserPreset(name string) ([]config.Preset, error) {
	a.ioMu.Lock()
	defer a.ioMu.Unlock()
	if _, err := config.DeleteUserPreset(a.appDataDir, name); err != nil {
		return nil, err
	}
	return a.allPresets(false)
}

// ExportPresetToFile asks for a destination and writes the preset as JSON.
func (a *App) ExportPresetToFile(p config.Preset) (string, error) {
	data, err := config.MarshalPresetJSON(p)
	if err != nil {
		return "", err
	}
	path, err := wailsruntime.SaveFileDialog(a.context(), wailsruntime.SaveDialogOptions{
		DefaultFilename: "chat-wheel-preset.json",
		Filters:         []wailsruntime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return "", err
	}
	return path, config.AtomicWrite(path, data)
}

// ImportPresetFromFile asks for a preset file; it returns nil when cancelled.
func (a *App) ImportPresetFromFile() (*config.Preset, error) {
	path, err := wailsruntime.OpenFileDialog(a.context(), wailsruntime.OpenDialogOptions{
		Filters: []wailsruntime.FileFilter{{DisplayName: "JSON (*.json)", Pattern: "*.json"}},
	})
	if err != nil || path == "" {
		return nil, err
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxImportBytes+1))
	if err != nil {
		return nil, err
	}
	if len(data) > maxImportBytes {
		return nil, fmt.Errorf("preset file exceeds %d bytes", maxImportBytes)
	}
	p, err := config.ParsePresetJSON(data)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// OpenConfigFolder reveals the account's cfg folder (or its nearest existing parent).
func (a *App) OpenConfigFolder(accountID string) error {
	acc, err := a.account(accountID)
	if err != nil {
		return err
	}
	dir := acc.ConfigDir
	for {
		if st, err := os.Stat(dir); err == nil && st.IsDir() {
			break
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return errors.New("config folder not found")
		}
		dir = parent
	}
	var cmd *exec.Cmd
	switch goruntime.GOOS {
	case "windows":
		cmd = exec.Command("explorer", dir)
	case "darwin":
		cmd = exec.Command("open", dir)
	default:
		cmd = exec.Command("xdg-open", dir)
	}
	if err := cmd.Start(); err != nil {
		return err
	}
	go func() { _ = cmd.Wait() }()
	return nil
}
