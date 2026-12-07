// Command tray generates Yoho Music's tray icons from resources/icon.png:
// internal/app/tray/tray-template.png (36×36 black-on-transparent macOS menu
// bar template icon) and internal/app/tray/tray.png (64×64 color notification
// area icon for Windows and Linux).
//
// Run it from the repository root:
//
//	go run ./icon/tray
//
// With -preview dir, it also writes the template icon over light and dark menu
// bars, enlarged, to check by eye.
package main

import (
	"flag"
	"image"
	"image/color"
	"image/png"
	"log"
	"math"
	"os"
	"path/filepath"
)

func loadNRGBA(name string) *image.NRGBA {
	f, err := os.Open(name)
	if err != nil {
		log.Fatal(err)
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		log.Fatal(err)
	}
	b := src.Bounds()
	dst := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	for y := 0; y < b.Dy(); y++ {
		for x := 0; x < b.Dx(); x++ {
			dst.Set(x, y, color.NRGBAModel.Convert(src.At(b.Min.X+x, b.Min.Y+y)))
		}
	}
	return dst
}

// extractMark recovers the Yoho Music "Y" glyph alpha mask from the warm cream
// squircle icon (#F5E8DC background, #1C1B18 mark) and scales it into a px×px
// pure-black template icon.
func extractMark(src *image.NRGBA, px int) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	bgR, bgG, bgB := 245.0, 232.0, 220.0
	fgR, fgG, fgB := 28.0, 27.0, 24.0
	dR, dG, dB := fgR-bgR, fgG-bgG, fgB-bgB
	denom := dR*dR + dG*dG + dB*dB

	alpha := make([]float64, w*h)
	minX, minY, maxX, maxY := w, h, 0, 0
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			c := src.NRGBAAt(x, y)
			if c.A < 250 {
				continue
			}
			t := ((float64(c.R)-bgR)*dR + (float64(c.G)-bgG)*dG + (float64(c.B)-bgB)*dB) / denom
			if t <= 0.02 {
				continue
			}
			if t > 1 {
				t = 1
			}
			alpha[y*w+x] = t
			if t > 0.25 {
				minX, minY = min(minX, x), min(minY, y)
				maxX, maxY = max(maxX, x), max(maxY, y)
			}
		}
	}

	// Fit the glyph height to 28/36 of the square, centered horizontally and vertically.
	gw, gh := float64(maxX-minX+1), float64(maxY-minY+1)
	cx, cy := float64(minX+maxX)/2, float64(minY+maxY)/2
	fit := float64(px) * 28.0 / 36.0
	scale := fit / max(gw, gh)

	out := image.NewNRGBA(image.Rect(0, 0, px, px))
	const samples = 8
	for y := 0; y < px; y++ {
		for x := 0; x < px; x++ {
			sum := 0.0
			for j := range samples {
				for i := range samples {
					sx := cx + ((float64(x)+(float64(i)+0.5)/samples)-float64(px)/2)/scale
					sy := cy + ((float64(y)+(float64(j)+0.5)/samples)-float64(px)/2)/scale
					ix, iy := int(math.Floor(sx)), int(math.Floor(sy))
					if ix >= 0 && iy >= 0 && ix < w && iy < h {
						sum += alpha[iy*w+ix]
					}
				}
			}
			a := uint8(math.Round(sum / float64(samples*samples) * 255))
			if a > 0 {
				out.SetNRGBA(x, y, color.NRGBA{0, 0, 0, a})
			}
		}
	}
	return out
}

// downsampleArea averages src down to dstSize×dstSize with premultiplied alpha.
func downsampleArea(src *image.NRGBA, dstSize int) *image.NRGBA {
	w, h := src.Bounds().Dx(), src.Bounds().Dy()
	fx, fy := w/dstSize, h/dstSize
	dst := image.NewNRGBA(image.Rect(0, 0, dstSize, dstSize))
	for y := range dstSize {
		for x := range dstSize {
			var rSum, gSum, bSum, aSum float64
			for dy := range fy {
				for dx := range fx {
					c := src.NRGBAAt(x*fx+dx, y*fy+dy)
					a := float64(c.A) / 255
					rSum += float64(c.R) * a
					gSum += float64(c.G) * a
					bSum += float64(c.B) * a
					aSum += a
				}
			}
			aAvg := aSum / float64(fx*fy)
			if aAvg <= 1e-6 {
				continue
			}
			dst.SetNRGBA(x, y, color.NRGBA{
				R: uint8(math.Round(rSum / aSum)),
				G: uint8(math.Round(gSum / aSum)),
				B: uint8(math.Round(bSum / aSum)),
				A: uint8(math.Round(aAvg * 255)),
			})
		}
	}
	return dst
}

// preview puts the icon on a light menu bar and a dark one, tinted as
// macOS tints it, and enlarged with nearest pixels so each one shows.
func preview(icon *image.NRGBA, zoom int) *image.NRGBA {
	w := icon.Bounds().Dx()
	pad := w / 3
	side := w + 2*pad
	out := image.NewNRGBA(image.Rect(0, 0, side*2*zoom, side*zoom))
	grounds := []color.NRGBA{{236, 236, 238, 255}, {40, 40, 44, 255}}
	inks := []float64{0, 255}
	for g := range grounds {
		for y := 0; y < side; y++ {
			for x := 0; x < side; x++ {
				c := grounds[g]
				if ix, iy := x-pad, y-pad; ix >= 0 && iy >= 0 && ix < w && iy < w {
					a := float64(icon.NRGBAAt(ix, iy).A) / 255
					mix := func(v uint8) uint8 { return uint8(float64(v)*(1-a) + inks[g]*a) }
					c = color.NRGBA{mix(c.R), mix(c.G), mix(c.B), 255}
				}
				for dy := 0; dy < zoom; dy++ {
					for dx := 0; dx < zoom; dx++ {
						out.SetNRGBA((g*side+x)*zoom+dx, y*zoom+dy, c)
					}
				}
			}
		}
	}
	return out
}

func save(name string, img image.Image) {
	f, err := os.Create(name)
	if err != nil {
		log.Fatal(err)
	}
	if err := png.Encode(f, img); err != nil {
		log.Fatal(err)
	}
	if err := f.Close(); err != nil {
		log.Fatal(err)
	}
}

func main() {
	src := flag.String("src", "resources/icon.png", "source 1024×1024 app icon")
	out := flag.String("o", "internal/app/tray/tray-template.png", "where to write the template icon")
	colorOut := flag.String("color", "internal/app/tray/tray.png", "where to write the 64×64 color tray icon")
	dir := flag.String("preview", "", "a directory for previews")
	flag.Parse()

	appIcon := loadNRGBA(*src)
	tmpl := extractMark(appIcon, 36)
	save(*out, tmpl)
	if *colorOut != "" {
		save(*colorOut, downsampleArea(appIcon, 64))
	}
	if *dir != "" {
		save(filepath.Join(*dir, "preview-2x.png"), preview(tmpl, 8))
		save(filepath.Join(*dir, "preview-1x.png"), preview(extractMark(appIcon, 18), 12))
	}
}
