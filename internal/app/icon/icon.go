// Package icon loads the app's vendored Kubai Line icons.
package icon

import (
	"embed"
	"fmt"
	"io/fs"
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

//go:embed svg motion.json LICENSE-KUBAI-ICONS
var artwork embed.FS

var all = sync.OnceValue(func() map[string]*ui.SVG {
	icons := make(map[string]*ui.SVG)
	err := fs.WalkDir(artwork, "svg", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		svg, err := parse(path)
		if err != nil {
			return err
		}
		icons[strings.TrimSuffix(strings.TrimPrefix(path, "svg/"), ".svg")] = svg
		return nil
	})
	if err != nil {
		panic(err)
	}
	return icons
})

// Solid returns a Line Solid icon by its Kubai name.
func Solid(name string) *ui.SVG { return Must(name) }

// Outline returns the Line Outline variant of a vendored icon.
func Outline(name string) *ui.SVG { return Must("outline/" + name) }

// Must returns an icon by its asset name, without the .svg extension.
// It panics if the asset is missing or an embedded SVG cannot be parsed.
func Must(name string) *ui.SVG {
	svg := all()[name]
	if svg == nil {
		panic(fmt.Sprintf("unknown Kubai icon %q", name))
	}
	return svg
}

func parse(path string) (*ui.SVG, error) {
	data, err := artwork.ReadFile(path)
	if err != nil {
		return nil, err
	}
	svg, err := ui.ParseSVG(data)
	if err != nil {
		return nil, fmt.Errorf("parse Kubai icon %s: %w", path, err)
	}
	return svg, nil
}
