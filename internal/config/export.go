package config

import (
	"strconv"
	"strings"
)

type FallbackExport struct {
	SingleLine string `json:"singleLine"`
	MultiLine  string `json:"multiLine"`
	CfgContent string `json:"cfgContent"`
}

// BuildConsoleCommands renders the in-game console fallback. host_writeconfig
// makes Dota 2 itself persist (and cloud-sync) the values.
func BuildConsoleCommands(phrases [SlotCount]int) FallbackExport {
	cmds := make([]string, 0, SlotCount)
	for i, id := range phrases {
		cmds = append(cmds, phrasePrefix+strconv.Itoa(i)+" "+strconv.Itoa(id))
	}
	var multi strings.Builder
	for _, c := range cmds {
		multi.WriteString(c + "\n")
	}
	multi.WriteString("host_writeconfig\n")

	var cfg strings.Builder
	cfg.WriteString("// Dota 2 chat wheel layout\n")
	cfg.WriteString("// Run in the in-game console:  exec chatwheel_apply\n")
	cfg.WriteString("// Slots 0-7 = wheel 1, 8-15 = wheel 2 (clockwise from the right).\n")
	cfg.WriteString(multi.String())

	return FallbackExport{
		SingleLine: strings.Join(cmds, "; ") + "; host_writeconfig",
		MultiLine:  multi.String(),
		CfgContent: cfg.String(),
	}
}
