package app

import (
	_ "embed"
	"fmt"
	"sync"
	"time"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"

	"yoho-music/internal/player"
)

//go:embed assets/YohoAvatar.png
var yohoAvatarPNG []byte

var (
	yohoAvatarOnce sync.Once
	yohoAvatarBmp  *ui.Bitmap
)

func yohoAvatar() *ui.Bitmap {
	yohoAvatarOnce.Do(func() {
		if bmp, err := ui.DecodeBitmap(yohoAvatarPNG); err == nil {
			yohoAvatarBmp = bmp
		}
	})
	return yohoAvatarBmp
}

// palette holds the app's colors, for the light and the dark appearance.
type palette struct {
	dark      bool
	bg        style.Color // primary paper surface
	sidebar   style.Color // secondary neutral surface
	chip      style.Color // subtle chip and active row tint
	text      style.Color
	muted     style.Color
	faint     style.Color
	line      style.Color // paper divider
	barLine   style.Color // floating bar and popover border
	hairline  style.Color // thin structural divider
	hover     style.Color
	press     style.Color
	accent    style.Color
	onAccent  style.Color
	button    style.Color // primary inverted button fill
	onButton  style.Color // text and icon on primary button
	cardShade style.Color
	subtle    style.Color // secondary pill button fill
}

var lightPalette = palette{
	bg:        style.Hex("#ffffff"),
	sidebar:   style.Hex("#f5f5f7"),
	chip:      style.Hex("#fafaf9"),
	text:      style.Hex("#09090b"),
	muted:     style.Hex("#71717a"),
	faint:     style.Hex("#86868b"),
	line:      style.Hex("#e4e4e7"),
	barLine:   style.Hex("#ebebeb"),
	hairline:  style.Hex("#e4e4e7"),
	hover:     style.RGBA(9, 9, 11, 0.04),
	press:     style.RGBA(9, 9, 11, 0.08),
	accent:    style.Hex("#1d1d1f"),
	onAccent:  style.Hex("#ffffff"),
	button:    style.Hex("#27272a"),
	onButton:  style.Hex("#ffffff"),
	cardShade: style.RGBA(0, 0, 0, 0.14),
	subtle:    style.Hex("#f5f5f7"),
}

var darkPalette = palette{
	dark:      true,
	bg:        style.Hex("#151517"),
	sidebar:   style.Hex("#1c1c20"),
	chip:      style.Hex("#242427"),
	text:      style.Hex("#f4f4f5"),
	muted:     style.Hex("#b0b0b9"),
	faint:     style.Hex("#71717a"),
	line:      style.Hex("#343438"),
	barLine:   style.Hex("#27272a"),
	hairline:  style.Hex("#343438"),
	hover:     style.RGBA(255, 255, 255, 0.06),
	press:     style.RGBA(255, 255, 255, 0.11),
	accent:    style.Hex("#f5f5f7"),
	onAccent:  style.Hex("#18181b"),
	button:    style.Hex("#ededf0"),
	onButton:  style.Hex("#18181b"),
	cardShade: style.RGBA(0, 0, 0, 0.45),
	subtle:    style.Hex("#242427"),
}

// appPalette resolves to lightPalette or darkPalette at paint time, so styles
// follow theme changes without bindings.
var appPalette = palette{
	bg:        style.LightDark(lightPalette.bg, darkPalette.bg),
	sidebar:   style.LightDark(lightPalette.sidebar, darkPalette.sidebar),
	chip:      style.LightDark(lightPalette.chip, darkPalette.chip),
	text:      style.LightDark(lightPalette.text, darkPalette.text),
	muted:     style.LightDark(lightPalette.muted, darkPalette.muted),
	faint:     style.LightDark(lightPalette.faint, darkPalette.faint),
	line:      style.LightDark(lightPalette.line, darkPalette.line),
	barLine:   style.LightDark(lightPalette.barLine, darkPalette.barLine),
	hairline:  style.LightDark(lightPalette.hairline, darkPalette.hairline),
	hover:     style.LightDark(lightPalette.hover, darkPalette.hover),
	press:     style.LightDark(lightPalette.press, darkPalette.press),
	accent:    style.LightDark(lightPalette.accent, darkPalette.accent),
	onAccent:  style.LightDark(lightPalette.onAccent, darkPalette.onAccent),
	button:    style.LightDark(lightPalette.button, darkPalette.button),
	onButton:  style.LightDark(lightPalette.onButton, darkPalette.onButton),
	cardShade: style.LightDark(lightPalette.cardShade, darkPalette.cardShade),
	subtle:    style.LightDark(lightPalette.subtle, darkPalette.subtle),
}

var (
	pillAccentHover = style.LightDark(
		style.Hex("#27272a"),
		style.Hex("#ffffff"),
	)
	pillButtonHover = style.LightDark(
		style.Hex("#3f3f46"),
		style.Hex("#ffffff"),
	)
	pillSubtleHover = style.LightDark(
		style.Hex("#ebebee"),
		style.Hex("#2e2e33"),
	)
	collectionActiveRowBg = style.LightDark(
		style.RGBA(255, 255, 255, 0.58),
		style.RGBA(255, 255, 255, 0.10),
	)
	collectionSubtleBtnBg = style.LightDark(
		style.RGBA(255, 255, 255, 0.62),
		style.RGBA(255, 255, 255, 0.10),
	)
	collectionSubtleBtnHover = style.LightDark(
		style.RGBA(255, 255, 255, 0.78),
		style.RGBA(255, 255, 255, 0.16),
	)
	collectionBackBg = style.LightDark(
		style.RGBA(255, 255, 255, 0.72),
		style.RGBA(36, 36, 40, 0.68),
	)
	collectionBackHover = style.LightDark(
		style.RGBA(255, 255, 255, 0.88),
		style.RGBA(52, 52, 58, 0.82),
	)
	collectionBackBorder = style.LightDark(
		style.RGBA(9, 9, 11, 0.08),
		style.RGBA(255, 255, 255, 0.14),
	)
	collectionBackInk = style.LightDark(
		style.Hex("#27272a"),
		style.Hex("#e4e4e7"),
	)
	cardTitleColor = style.LightDark(
		style.Hex("#191919"),
		darkPalette.text,
	)
	cardSubColor = style.LightDark(
		style.Hex("#a6a6a6"),
		darkPalette.muted,
	)
	playBadgeBg = style.LightDark(
		style.Hex("#191919"),
		style.Hex("#f4f4f5"),
	)
	playBadgeInk = style.LightDark(
		style.Hex("#ffffff"),
		style.Hex("#141416"),
	)
	coverBorderTint = style.LightDark(
		style.RGBA(9, 9, 11, 0.06),
		style.RGBA(255, 255, 255, 0.10),
	)
	// Semantic accents for plugin market badges, cards, and soft destructive/error states.
	marketCardBg = style.LightDark(
		style.Hex("#ffffff"),
		style.Hex("#1c1c20"),
	)
	marketCardBorderHover = style.LightDark(
		style.Hex("#c7c7d1"),
		style.Hex("#4a4a55"),
	)
	marketTrayBg = style.LightDark(
		style.Hex("#f2f2f5"),
		style.Hex("#26262c"),
	)
	marketDescColor = style.LightDark(
		style.Hex("#3f3f46"),
		style.Hex("#c4c4cc"),
	)
	marketSuccessColor = style.LightDark(
		style.Hex("#17734a"),
		style.Hex("#76d4a2"),
	)
	marketKindColor = style.LightDark(
		style.Hex("#4f46e5"),
		style.Hex("#818cf8"),
	)
	marketSoftRed = style.LightDark(
		style.Hex("#e56b6f"),
		style.Hex("#f28b8d"),
	)
	marketSoftRedHover = style.LightDark(
		style.RGBA(239, 68, 68, 0.10),
		style.RGBA(248, 113, 113, 0.14),
	)
	dialogBackdropTint     = style.RGBA(17, 16, 21, 0.36)
	dialogLightShadow      = style.LightDark(style.RGBA(0, 0, 0, 0.24), style.RGBA(0, 0, 0, 0.50))
	collectionBackdropVeil = ui.LinearGradient{
		Angle: 180,
		Stops: []ui.GradientStop{
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0.66), style.RGBA(21, 21, 23, 0.62)), At: 0},
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0.88), style.RGBA(21, 21, 23, 0.84)), At: 0.72},
			{Color: style.LightDark(style.RGBA(255, 255, 255, 0.98), style.RGBA(21, 21, 23, 0.96)), At: 1},
		},
	}
)

// useAccent applies the achromatic ink/paper palette to a MyGo theme.
func useAccent(t *ui.Theme, p palette) {
	t.Background = p.bg
	t.Surface = p.sidebar
	t.Text = p.text
	t.TextMuted = p.muted
	t.Border = p.line
	t.Accent, t.AccentText = p.accent, p.onAccent
	t.Focus = p.accent
	if p.dark {
		t.AccentHover = style.Hex("#ffffff")
		t.AccentPressed = style.Hex("#d4d4d8")
	} else {
		t.AccentHover = style.Hex("#27272a")
		t.AccentPressed = style.Hex("#09090b")
	}
}

func appThemes() (light, dark *ui.Theme) {
	light = ui.LightTheme()
	useAccent(light, lightPalette)
	light.Selection = lightPalette.accent.Alpha(0.18)
	dark = ui.DarkTheme()
	useAccent(dark, darkPalette)
	dark.Selection = darkPalette.accent.Alpha(0.22)
	return light, dark
}

func paletteFor(t *ui.Theme) palette {
	if t.Dark {
		return darkPalette
	}
	return lightPalette
}

var (
	roundBtnTransition = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true})
	pillBtnTransition  = ui.Animate(&ui.Transition{Animation: ui.Snappy, Colors: true, Pose: true})
	hoverColor120      = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 120 * time.Millisecond}, Colors: true})
	hoverColor100      = ui.Animate(&ui.Transition{Animation: ui.Animation{Duration: 100 * time.Millisecond}, Colors: true})
)

// iconButton is a borderless button showing an icon, which a soft circle
// marks under the pointer and which gives a little as it is pressed.
func iconButton(icon *ui.SVG, size float32, color style.Color, label string) ui.Element {
	b := roundButton(size, color, label)
	b.Children(func() { buttonGlyph(b, icon, size) })
	return b
}

// iconButtonDyn is an iconButton whose icon, color, and label follow functions.
func iconButtonDyn(icon func() *ui.SVG, size float32, color func() style.Color, label func() string) ui.Element {
	b := ui.ButtonBase().Style(
		style.Width(size+16), style.Height(size+16),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999),
		style.TextColor(color),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.RGBA(128, 128, 128, 0.14))),
		iconButtonFeedback(roundBtnTransition, 0.88),
	).Label(label)
	b.Children(func() { buttonGlyphDyn(b, icon, size) })
	return b
}

// playButton is the icon button that plays and pauses, its icon turning
// from one into the other.
func playButton(playing func() bool, size float32, color style.Color) ui.Element {
	b := roundButton(size, color, T("Play/Pause"))
	b.Children(func() { playPause(b, playing, size) })
	return b
}

// playPause draws the icon of a button that plays and pauses: as it
// goes from one to the other, the icon going shrinks and fades as the one
// coming grows in, with a little spring.
func playPause(b ui.Element, playing func() bool, size float32) {
	glyph := func() *ui.SVG {
		if playing() {
			return iconPause
		}
		return iconPlay
	}
	frame := buttonIconMotion(b, glyph, nil)
	v := ui.AnimateTo(func() float32 {
		if playing() {
			return 1
		}
		return 0
	}, ui.Animation{Spring: ui.SpringOptions{Duration: 240 * time.Millisecond, Bounce: 0.18}})
	ui.Box().Style(style.Width(size), style.Height(size)).Children(func() {
		ui.Icon(func() *ui.SVG {
			if playing() {
				return iconPlay
			}
			return frame(iconPlay)
		}).Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0),
			style.Width(size), style.Height(size),
			ui.LiveOpacity(func() float32 {
				shown := 1 - v.Get()
				if shown <= 0.01 {
					return 0
				}
				return min(shown, 1)
			}),
			ui.LivePose(func() style.Transform {
				sc := 1 - 0.16*v.Get()
				return style.Transform{Scale: sc}
			}),
		)
		ui.Icon(func() *ui.SVG {
			if playing() {
				return frame(iconPause)
			}
			return iconPause
		}).Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0),
			style.Width(size), style.Height(size),
			ui.LiveOpacity(func() float32 {
				shown := v.Get()
				if shown <= 0.01 {
					return 0
				}
				return min(shown, 1)
			}),
			ui.LivePose(func() style.Transform {
				sc := 0.84 + 0.16*v.Get()
				return style.Transform{Scale: sc}
			}),
		)
	})
}

// roundButton is the button of iconButton, without its icon.
func roundButton(size float32, color style.Color, label string) ui.Element {
	return ui.ButtonBase().Style(
		style.Width(size+16), style.Height(size+16),
		style.Align(style.Center), style.Justify(style.Center),
		style.Radius(999),
		style.TextColor(color),
		style.Background(style.Transparent),
		style.Hover(style.Background(style.RGBA(128, 128, 128, 0.14))),
		iconButtonFeedback(roundBtnTransition, 0.88),
	).Label(label)
}

func pillHoverColor(bg style.Color) style.Color {
	switch bg {
	case appPalette.accent:
		return pillAccentHover
	case appPalette.button:
		return pillButtonHover
	case appPalette.subtle:
		return pillSubtleHover
	case collectionSubtleBtnBg:
		return collectionSubtleBtnHover
	default:
		return bg.Mix(style.RGB(255, 255, 255), 0.12)
	}
}

// paperWidthPercent is the centered fluid width of the paper content column.
const paperWidthPercent = 78

const (
	// collectionWidthPercent and collectionMaxWidth bound collection detail pages (albums, playlists, shows).
	collectionWidthPercent = 84
	collectionMaxWidth     = 920
	collectionHeroBottom   = 26
)

// paperWrap centers content in a 78%-wide paper column matching the floating header.
func paperWrap(children func()) ui.Element {
	return ui.Column().Style(
		style.Width(style.Percent(paperWidthPercent)),
		style.AlignSelf(style.Center),
	).Children(children)
}

// paperMarginX returns the horizontal margin outside the centered 78% paper column.
func paperMarginX(winWidth float32) float32 {
	if winWidth <= 0 {
		return 0
	}
	return winWidth * (100 - paperWidthPercent) / 200
}

// collectionContentWidth returns the width of the centered 84% (max 920pt) collection column.
func collectionContentWidth(winWidth float32) float32 {
	if winWidth <= 0 {
		return 0
	}
	return min(float32(collectionMaxWidth), winWidth*collectionWidthPercent/100)
}

// collectionMarginX returns the horizontal margin outside the centered collection column.
func collectionMarginX(winWidth float32) float32 {
	if winWidth <= 0 {
		return 0
	}
	return max(0, (winWidth-collectionContentWidth(winWidth))/2)
}

// collectionWrap centers collection detail content in an 84%-wide (max 920pt) column.
func collectionWrap(children func()) ui.Element {
	return ui.Column().Style(
		style.Width(style.Percent(collectionWidthPercent)),
		style.MaxWidth(collectionMaxWidth),
		style.AlignSelf(style.Center),
	).Children(children)
}

// collectionHero lays out the artwork and details at the top of a collection.
func collectionHero(bottom float32, artwork, details func()) {
	ui.Row().Style(style.Gap(28), style.Align(style.End), style.Padding(0, 0, bottom, 0)).Children(func() {
		artwork()
		ui.Column().Style(style.Grow(1), style.Shrink(1), style.MinWidth(0), style.Gap(6)).Children(details)
	})
}

func (a *app) collectionHeroCover(artwork func(), extra ...style.Attr) {
	ui.Box().Style(
		style.Width(heroCoverSize), style.Height(heroCoverSize), style.Radius(14), style.NoShrink(true),
		style.BorderWidth(1), style.BorderColor(coverBorderTint),
		style.Shadow(style.BoxShadow{X: 0, Y: 10, Blur: 24, Color: a.pal.cardShade}),
	).Style(extra...).Children(artwork)
}

func (a *app) collectionArtworkHero(kind, title, coverURL string, bottom float32, details func()) {
	collectionHero(bottom, func() {
		a.collectionHeroCover(func() { a.coverFillFallback(coverURL, title, 600, 14) })
	}, func() {
		ui.Text(kind).Style(style.FontSize(12), style.FontWeight(600), style.TextColor(a.pal.muted))
		ui.Text(title).Style(style.FontSize(28), style.FontWeight(700), style.LetterSpacing(-0.5), style.MaxLines(2), style.LineHeight(1.2))
		details()
	})
}

func collectionHeroActions(children func()) {
	ui.Row().Style(style.Gap(10), style.Margin(10, 0, 0, 0)).Children(children)
}

// collectionBackdrop paints a full-bleed blurred cover texture (reusing artwork.backdrop
// when available, or a deterministic diagonal gradient when no cover exists) under a
// paper-colored vertical veil so collection pages feel atmospheric without hurting GPU cost.
func (a *app) collectionBackdrop(title, coverURL string) {
	ui.Box().Key("collection-backdrop").Style(
		style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
		style.Overflow(style.Clip),
	).PassThrough(true).Children(func() {
		if coverURL == "" {
			ui.Box().Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				ui.GradientFill(coverGradientFor(title)),
				style.Opacity(0.34),
			).PassThrough(true)
		} else {
			key := sized(coverURL, 600)
			if art := a.art.get(key, true); art != nil && art.backdrop != nil {
				ui.Image(art.backdrop).Fit(ui.Cover).Style(
					style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				).PassThrough(true)
			} else {
				bmp := ui.NewMemo(func() *ui.Bitmap { return backdrop(a.art.watch(key, true)) })
				in := ui.AnimateTo(func() float32 {
					if bmp.Get() != nil {
						return 1
					}
					return 0
				}, artFade)
				ui.Show(func() bool { return in.Get() < 1 }, func() {
					ui.Box().Style(
						style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
						ui.GradientFill(coverGradientFor(title)),
						ui.LiveOpacity(func() float32 { return 0.30 * (1 - in.Get()) }),
					).PassThrough(true)
				})
				ui.Show(func() bool { return bmp.Get() != nil }, func() {
					ui.Image(func() ui.ImageSource { return bmp.Get() }).Fit(ui.Cover).Style(
						style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
						ui.LiveOpacity(in),
					).PassThrough(true)
				})
			}
		}
		ui.Box().Style(
			style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
			ui.GradientFill(collectionBackdropVeil),
		).PassThrough(true)
	})
}

// dashedDivider draws a 1px horizontal dashed rule (4pt solid + 4pt gap).
func dashedDivider(lineColor style.Color) ui.Element {
	return ui.Box().Style(
		style.Width(style.Fill),
		style.Height(1),
		style.Margin(8, 0),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		c := p.Theme().Resolve(lineColor)
		for x := r.X; x < r.X+r.W; x += 8 {
			w := min(float32(4), r.X+r.W-x)
			p.Fill(ui.Rect{X: x, Y: r.Y, W: w, H: 1}, c, 0)
		}
	})
}

// coverGradients are the 6 diagonal [untitled] fallback gradients for tracks/albums without artwork.
var coverGradients = [][2]style.Color{
	{style.Hex("#fa2cd1"), style.Hex("#802be4")},
	{style.Hex("#1b2838"), style.Hex("#c9a27c")},
	{style.Hex("#2d3a3a"), style.Hex("#6b8f71")},
	{style.Hex("#2b1d19"), style.Hex("#8c4a32")},
	{style.Hex("#1e3c72"), style.Hex("#f6b93b")},
	{style.Hex("#4a3f55"), style.Hex("#9b72aa")},
}

// coverGradientFor returns a deterministic 135° diagonal gradient for key.
func coverGradientFor(key string) ui.LinearGradient {
	var sum uint32
	for i := 0; i < len(key); i++ {
		sum = sum*31 + uint32(key[i])
	}
	pair := coverGradients[int(sum)%len(coverGradients)]
	return ui.LinearGradient{Angle: 135, From: pair[0], To: pair[1]}
}

// pillButton is a rounded button with an icon and a label.
func pillButton(icon *ui.SVG, label string, bg, fg style.Color) ui.Element {
	b := ui.ButtonBase().Style(
		style.Height(36), style.Padding(0, 18, 0, 18), style.Gap(8),
		style.Radius(999), style.Align(style.Center),
		style.TextColor(fg), style.Background(bg),
		style.Hover(style.Background(pillHoverColor(bg))),
		iconButtonFeedback(pillBtnTransition, 0.96),
	)
	b.Children(func() {
		if icon != nil {
			buttonGlyph(b, icon, 14)
		}
		ui.Text(label).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true))
	})
	return b
}

// pillButtonDyn is a pillButton whose icon and label can change reactively.
func pillButtonDyn(icon func() *ui.SVG, label func() string, bg, fg style.Color) ui.Element {
	b := ui.ButtonBase().Style(
		style.Height(36), style.Padding(0, 18, 0, 18), style.Gap(8),
		style.Radius(999), style.Align(style.Center),
		style.TextColor(fg), style.Background(bg),
		style.Hover(style.Background(pillHoverColor(bg))),
		iconButtonFeedback(pillBtnTransition, 0.96),
	)
	b.Children(func() {
		if icon != nil {
			frame := buttonIconMotion(b, icon, nil)
			ui.Show(func() bool { return icon() != nil }, func() {
				ui.Icon(func() *ui.SVG { return frame(icon()) }).Style(style.Width(14), style.Height(14))
			})
		}
		ui.Text(label).Style(style.FontSize(14), style.FontWeight(600), style.SingleLine(true))
	})
	return b
}

// cover shows an artwork, or a placeholder of the same size while it loads.
func (a *app) cover(url string, px int, size, radius float32) ui.Element {
	p := a.pal
	box := ui.Box().Style(
		style.Width(size), style.Height(size),
		style.Radius(radius),
		style.Align(style.Center), style.Justify(style.Center),
	)
	key := sized(url, px)
	if url == "" {
		box.Style(style.Background(p.hover)).Children(func() {
			ui.Icon(iconNote).Style(style.Width(size*0.3), style.Height(size*0.3), style.TextColor(p.faint))
		})
		return box
	}
	if art := a.art.get(key, false); art != nil {
		if art.bmp != nil {
			box.Children(func() {
				ui.Image(art.bmp).Fit(ui.Cover).Style(
					style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
					style.Radius(radius),
				)
			})
			return box
		}
		box.Style(style.Background(p.hover)).Children(func() {
			ui.Icon(iconNote).Style(style.Width(size*0.3), style.Height(size*0.3), style.TextColor(p.faint))
		})
		return box
	}
	// Still loading: subscribe to this cover's signal and fade in when ready.
	bmp := ui.NewMemo(func() *ui.Bitmap { return bitmap(a.art.watch(key, false)) })
	in := ui.AnimateTo(func() float32 {
		if bmp.Get() != nil {
			return 1
		}
		return 0
	}, artFade)
	showPlaceholder := ui.NewMemo(func() bool { return in.Get() < 1 })
	box.Style(style.Background(func() style.Color {
		if showPlaceholder.Get() {
			return p.hover
		}
		return style.Transparent
	})).Children(func() {
		ui.Show(showPlaceholder, func() {
			ui.Icon(iconNote).Style(
				style.Width(size*0.3), style.Height(size*0.3),
				style.TextColor(p.faint),
				ui.LiveOpacity(func() float32 { return 1 - in.Get() }),
			)
		})
		ui.Show(func() bool { return bmp.Get() != nil }, func() {
			ui.Image(func() ui.ImageSource { return bmp.Get() }).Fit(ui.Cover).Style(
				style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
				style.Radius(radius),
				ui.LiveOpacity(in),
			)
		})
	})
	return box
}

// bitmap returns the cover of art, nil while it loads.
func bitmap(art *artwork) *ui.Bitmap {
	if art == nil {
		return nil
	}
	return art.bmp
}

// backdrop returns the blurred cover of art, nil while it loads.
func backdrop(art *artwork) *ui.Bitmap {
	if art == nil {
		return nil
	}
	return art.backdrop
}

// artFade is how an artwork fades in over its placeholder.
var artFade = ui.Animation{Duration: 320 * time.Millisecond}

// artImage fills its parent with bmp, its corners rounded by radius, fading in
// via in (or shown directly if in is nil).
func artImage(bmp *ui.Bitmap, radius float32) {
	if bmp == nil {
		return
	}
	ui.Image(bmp).Fit(ui.Cover).Style(
		style.Position(style.Absolute), style.Top(0), style.Left(0), style.Right(0), style.Bottom(0),
		style.Radius(radius),
	)
}

// clock formats a duration as minutes and seconds.
func clock(d time.Duration) string {
	if d < 0 {
		d = 0
	}
	s := int(d.Round(time.Second) / time.Second)
	return fmt.Sprintf("%d:%02d", s/60, s%60)
}

// greeting returns what to say at this hour.
func greeting(now time.Time) string {
	switch h := now.Hour(); {
	case h < 5:
		return T("Good night")
	case h < 12:
		return T("Good morning")
	case h < 18:
		return T("Good afternoon")
	default:
		return T("Good evening")
	}
}

// bars draws n bars of an equalizer in r, from the levels of what plays,
// smoothed in st between frames; idle bars rest low.
type barState struct {
	h    [player.Bands]float32
	last time.Time
}

func (st *barState) step(now time.Time, target [player.Bands]float32, live bool) {
	dt := float32(now.Sub(st.last).Seconds())
	if st.last.IsZero() || dt > 0.2 {
		dt = 0.016
	}
	st.last = now
	for i := range st.h {
		tg := target[i]
		if !live {
			tg = 0
		}
		k := float32(18) // rises fast
		if tg < st.h[i] {
			k = 6 // falls slowly
		}
		st.h[i] += (tg - st.h[i]) * min(1, k*dt)
	}
}

// group returns the mean of bands [from, to).
func (st *barState) group(from, to int) float32 {
	var s float32
	for i := from; i < to; i++ {
		s += st.h[i]
	}
	return s / float32(to-from)
}

func drawBars(p *ui.Painter, r ui.Rect, st *barState, n int, color style.Color, minH float32) {
	gap := r.W / float32(n) * 0.38
	w := (r.W - gap*float32(n-1)) / float32(n)
	per := player.Bands / n
	for i := range n {
		// Shape the response: low bands are loud already.
		v := st.group(i*per, (i+1)*per)
		v = v * v * 1.15
		h := max(minH, min(r.H, r.H*v))
		x := r.X + float32(i)*(w+gap)
		p.Fill(ui.Rect{X: x, Y: r.Y + (r.H-h)/2, W: w, H: h}, color, w/2)
	}
}

// segmented is an achromatic capsule segmented control: equal-width segments in
// a rounded neutral pill track, with an inverted ink/paper capsule sliding smoothly
// to the chosen segment.
func segmented(selected *ui.Signal[int], onChange func(int), labels ...string) {
	const height, inset = 32, 3
	const outerRadius = height / 2
	const pillRadius = (height - 2*inset) / 2
	width := float32(0)
	for _, l := range labels {
		w := ui.ShapeText(l, style.FontSize(12.5), 0).Width
		width = max(width, w+26)
	}
	parts := ui.SegmentedBase(selected)
	at := ui.AnimateTo(func() float32 { return float32(selected.Get()) }, ui.Animation{Spring: ui.SpringOptions{Duration: 280 * time.Millisecond, Bounce: 0.08}})
	parts.Group.Style(
		style.Height(height), style.Padding(inset), style.Radius(outerRadius), style.Background(appPalette.sidebar),
	).Draw(func(p *ui.Painter, r ui.Rect) {
		pos := at.Peek()
		capsule := p.Theme().Resolve(appPalette.button)
		pill := ui.Rect{X: r.X + inset + pos*width, Y: r.Y + inset, W: width, H: r.H - 2*inset}
		p.Fill(pill, capsule, pillRadius)
	}).Children(func() {
		for i, l := range labels {
			idx := i
			seg := parts.Segment().Style(
				style.Width(width), style.Height(height-2*inset),
				style.Align(style.Center), style.Justify(style.Center),
				style.Radius(pillRadius),
				style.Dynamic(func() style.Attr {
					if selected.Get() == idx {
						return style.Hover(style.Background(style.Transparent))
					}
					return style.Hover(style.Background(appPalette.hover))
				}),
				style.Pressed(style.Scale(0.97)),
				style.Checked(style.Background(style.Transparent)),
			)
			seg.Children(func() {
				ui.Text(l).Style(
					style.FontSize(12.5),
					style.FontWeight(func() style.Weight {
						if selected.Get() == idx {
							return 600
						}
						return 500
					}),
					style.TextColor(func() style.Color {
						if selected.Get() == idx {
							return appPalette.onButton
						}
						return appPalette.muted
					}),
					style.SingleLine(true),
				)
			})
		}
	})
	ui.Effect(func() {
		at.Get()
		parts.Group.Repaint()
	})
	if onChange != nil {
		parts.Group.OnChange(func() {
			onChange(selected.Peek())
		})
	}
}

// paged is how a list loaded a page at a time is coming along.
type paged struct {
	loaded  bool // whether the first page came
	loading bool
	more    bool   // whether there is a page after those loaded
	err     string // why the last page didn't load
}

// pageFoot ends a list loaded a page at a time, asking next for the next
// page once it is within a screen of coming into view: where the last
// failed, it says so, with a button to try again.
func (a *app) pageFoot(pg func() paged, next func()) {
	foot := ui.Row().Key("foot").Style(style.Height(56), style.Gap(12), style.Align(style.Center), style.Justify(style.Center))
	foot.Children(func() {
		ui.Dynamic(func() {
			st := pg()
			switch {
			case st.loading:
				ui.Text(T("Loading…")).Style(style.FontSize(12.5), style.TextColor(a.pal.muted))
			case st.err != "":
				ui.Text(st.err).Style(style.FontSize(12.5), style.TextColor(a.pal.muted))
				ui.Button(T("Retry")).Key("retry").OnClick(func() {
					next()
				})
			}
		})
	})
	inView := foot.InView(ui.InViewOptions{Margin: style.Pad(800, 0, 800, 0)})
	ui.Watch(func() bool {
		st := pg()
		return inView.Get() && st.more && !st.loading && st.err == ""
	}, func(want, _ bool) {
		if want {
			next()
		}
	})
}
