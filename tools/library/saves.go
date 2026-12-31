package main

import (
	"sort"
	"strings"
)

// A flat peer cannot distinguish the same filename on different systems.
func registerSave(system, stem string) {
	if stem == "" || strings.HasPrefix(stem, ".") || strings.ContainsAny(stem, "<>:\"/\\|?*\r\n\t") || strings.Contains(strings.ToLower(stem), ".sync-conflict-") {
		return
	}
	name := stem + ".srm"
	line := system + "\t" + name
	k := strings.ToLower(name)
	if old, ok := saves[k]; ok && old != line {
		line = ""
	}
	saves[k] = line
}
func writeSaveIndex() {
	var lines []string
	for _, line := range saves {
		if line != "" {
			lines = append(lines, line)
		}
	}
	sort.Strings(lines)
	if len(lines) > 0 {
		must(atomic(home+"/.config/kennel/save-index.tsv", []byte(strings.Join(lines, "\n")+"\n"), false))
	}
}
