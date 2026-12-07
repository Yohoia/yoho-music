package icon

import (
	"io/fs"
	"testing"
)

// Every bundled icon parses at 24×24 with geometry MyGo can render.
func TestEmbeddedIcons(t *testing.T) {
	var count int
	err := fs.WalkDir(artwork, "svg", func(path string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() {
			return err
		}
		count++
		t.Run(path, func(t *testing.T) {
			svg, err := parse(path)
			if err != nil {
				t.Fatal(err)
			}
			if unsupported := svg.Unsupported(); len(unsupported) != 0 {
				t.Errorf("unsupported SVG features: %v", unsupported)
			}
			if w, h := svg.Size(); w != 24 || h != 24 {
				t.Errorf("size = %g×%g, want 24×24", w, h)
			}
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if count == 0 {
		t.Fatal("no embedded icons were checked")
	}
}
