package main

import (
	"strings"

	"github.com/nix-community/go-nix/pkg/narinfo"
)

func parseNarInfo(body string) (*narinfo.NarInfo, error) {
	const provenance = "Provenance: "
	if strings.HasPrefix(body, provenance) || strings.Contains(body, "\n"+provenance) {
		// The go-nix parser does not know this field. Keep it in the raw narinfo
		// served to Nix, but exclude it from the metadata validation view.
		var filtered strings.Builder
		for line := range strings.Lines(body) {
			if !strings.HasPrefix(line, provenance) {
				filtered.WriteString(line)
			}
		}
		body = filtered.String()
	}
	return narinfo.Parse(strings.NewReader(body))
}
