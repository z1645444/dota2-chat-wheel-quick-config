//go:build windows

package steam

import (
	"path/filepath"

	"golang.org/x/sys/windows/registry"
)

func readRegString(root registry.Key, path, name string, access uint32) string {
	k, err := registry.OpenKey(root, path, registry.QUERY_VALUE|access)
	if err != nil {
		return ""
	}
	defer k.Close()
	v, _, err := k.GetStringValue(name)
	if err != nil {
		return ""
	}
	return filepath.FromSlash(v) // SteamPath is stored with forward slashes
}

func candidateRoots() []string {
	return []string{
		readRegString(registry.CURRENT_USER, `Software\Valve\Steam`, "SteamPath", 0),
		readRegString(registry.LOCAL_MACHINE, `SOFTWARE\WOW6432Node\Valve\Steam`, "InstallPath", registry.WOW64_64KEY),
		readRegString(registry.LOCAL_MACHINE, `SOFTWARE\Valve\Steam`, "InstallPath", 0),
		`C:\Program Files (x86)\Steam`,
		`C:\Program Files\Steam`,
		`D:\Steam`,
	}
}
