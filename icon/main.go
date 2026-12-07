// Command icon writes the Yoho Music mark layer into AppIcon.icon and
// AppIcon-dev.icon (the Icon Composer documents that macOS 26 and later render
// in Liquid Glass) and can optionally render PNG previews with ictool.
//
// Run it from the repository root on a Mac with Xcode 26 or later:
//
//	go run ./icon
//
// The icon.json of each document (its background, glass and dark-mode colors)
// is edited by hand or in Icon Composer.
package main

import (
	"flag"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"os"
	"os/exec"
	"path/filepath"
)

const ictool = "/Applications/Xcode.app/Contents/Applications/Icon Composer.app/Contents/Executables/ictool"

// yohoMarkPath is the Yoho Music "Y" emblem scaled to Icon Composer's
// 1024-point full-bleed canvas.
const yohoMarkPath = `M370.33 165.53C383.6 165.44 396.36 167.69 408.85 172.08C418.05 175.32 426.37 180.75 434.04 186.65C439.77 191.05 445.05 196.61 449.36 202.36C493.43 261.16 440.97 332.49 458.78 396.71C465.21 419.88 475.32 441.64 492.43 458.87C497.14 463.61 501.71 470.59 508.56 472.46C511.27 473.2 513.84 472.38 515.72 470.34C519.82 465.86 524.44 446.63 526.37 439.95C537.67 400.71 551.63 361.07 572.32 325.67C592.84 290.56 623.1 259.53 663.46 248.86C690.8 241.63 725.14 249.99 739.8 276.13C763.12 317.73 740.24 371.8 708.32 402C688.73 420.53 664.56 434.01 639.52 443.73C615.98 452.87 590.92 460.26 570.01 474.9C550.25 488.73 535.08 509.65 526.67 532.2C519.1 552.45 513.66 573.71 511.65 595.26C509.67 616.39 511.35 637.53 512.47 658.64C513.45 677.37 514.99 695.99 517.78 714.54C522 742.48 531.12 769.3 531.46 797.83C531.57 806.53 530.86 815.32 528.46 823.72C521.98 846.48 501.9 866.96 477.2 866.97C467.85 866.98 458.94 864.27 451 859.39C428.63 845.66 424.67 817.94 429.43 794.13C433.67 772.94 448.75 752.34 460.94 734.92C469.46 722.75 477.12 710.18 483.73 696.88C499.84 664.5 504.01 622.23 504.01 586.56C504.01 566.45 503.29 545.61 498.5 525.98C494.53 509.67 488.83 494.57 479.53 480.52C460.35 451.56 428.92 431.37 399.81 413.61C357.39 387.73 307.84 352.66 288.01 305.42C280.53 287.59 275.9 267.98 277.96 248.54C282.9 201.74 323.69 165.88 370.33 165.53Z M659.88 304.09C628.08 303.11 594.7 335.75 584.94 364.3C577.12 387.18 582.45 415.71 611.42 415.9C644.93 416.11 675.93 383.93 686.39 354.01C694 332.24 686.52 304.9 659.88 304.09Z`

var icons = []struct {
	document, output, fill string
}{
	{"icon/AppIcon.icon", "resources/icon.png", "#1C1B18"},
	{"icon/AppIcon-dev.icon", "resources/icon-dev.png", "#F5E8DC"},
}

func main() {
	renderPNG := flag.Bool("render", false, "also render resources/icon*.png with ictool")
	flag.Parse()
	for _, ic := range icons {
		s := fmt.Sprintf("<svg xmlns=\"http://www.w3.org/2000/svg\" viewBox=\"0 0 1024 1024\">\n<path fill=%q fill-rule=\"evenodd\" d=%q/>\n</svg>\n", ic.fill, yohoMarkPath)
		if err := os.WriteFile(filepath.Join(ic.document, "Assets", "mark.svg"), []byte(s), 0o644); err != nil {
			log.Fatal(err)
		}
		if *renderPNG {
			if err := render(ic.document, ic.output); err != nil {
				log.Fatal(err)
			}
		}
	}
}

// render has ictool draw document as macOS does, and lays it on the
// 1024-pixel grid of macOS icons at output: an 824-pixel body, centered,
// over a soft shadow.
func render(document, output string) error {
	const canvas, body = 1024, 824
	dir, err := os.MkdirTemp("", "icon")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	drawn := filepath.Join(dir, "icon.png")
	size := fmt.Sprint(body)
	if out, err := exec.Command(ictool, document, "--export-image", "--output-file", drawn,
		"--platform", "macOS", "--rendition", "Default", "--width", size, "--height", size, "--scale", "1").CombinedOutput(); err != nil {
		return fmt.Errorf("ictool (it comes with Xcode 26 or later): %v\n%s", err, out)
	}
	if out, err := exec.Command("sips", "--matchTo", "/System/Library/ColorSync/Profiles/sRGB Profile.icc", drawn).CombinedOutput(); err != nil {
		return fmt.Errorf("sips: %v\n%s", err, out)
	}
	f, err := os.Open(drawn)
	if err != nil {
		return err
	}
	defer f.Close()
	src, err := png.Decode(f)
	if err != nil {
		return err
	}

	at := image.Pt((canvas-body)/2, (canvas-body)/2)
	dst := image.NewNRGBA(image.Rect(0, 0, canvas, canvas))
	shadow := image.NewAlpha(dst.Bounds())
	draw.Draw(shadow, src.Bounds().Add(at).Add(image.Pt(0, 12)), src, src.Bounds().Min, draw.Src)
	blur(shadow, 10)
	draw.DrawMask(dst, dst.Bounds(), image.NewUniform(color.NRGBA{A: 72}), image.Point{}, shadow, image.Point{}, draw.Over)
	draw.Draw(dst, src.Bounds().Add(at), src, src.Bounds().Min, draw.Over)

	out, err := os.Create(output)
	if err != nil {
		return err
	}
	if err := png.Encode(out, dst); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// blur approximates a Gaussian blur of the given radius with three box
// blurs in each direction.
func blur(m *image.Alpha, radius int) {
	w, h := m.Rect.Dx(), m.Rect.Dy()
	buf := make([]uint8, len(m.Pix))
	pass := func(src, dst []uint8, count, length, stride, step int) {
		for line := range count {
			base := line * stride
			sum := 0
			for i := -radius; i <= radius; i++ {
				sum += int(src[base+min(max(i, 0), length-1)*step])
			}
			for i := range length {
				dst[base+i*step] = uint8(sum / (2*radius + 1))
				sum += int(src[base+min(i+radius+1, length-1)*step]) - int(src[base+max(i-radius, 0)*step])
			}
		}
	}
	for range 3 {
		pass(m.Pix, buf, h, w, m.Stride, 1)
		pass(buf, m.Pix, w, h, 1, m.Stride)
	}
}
