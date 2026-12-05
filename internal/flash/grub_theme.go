// SPDX-License-Identifier: GPL-3.0-only
package flash

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"math"
	"strings"
)

// grubThemeAssets holds all generated files written under /boot/grub/themes/cinderboot/.
type grubThemeAssets struct {
	ThemeTxt string
	Files    map[string][]byte // relative path inside theme dir -> PNG bytes
}

// grubPalette defines the 24-bit RGB colors used to procedurally render the GRUB2 gfxterm theme.
type grubPalette struct {
	BgTop       color.NRGBA
	BgBottom    color.NRGBA
	Glow        color.NRGBA
	CardBg      color.NRGBA
	CardBorder  color.NRGBA
	Accent      color.NRGBA
	AccentHi    color.NRGBA
	SelectBg    color.NRGBA
	Text        color.NRGBA
	Muted       color.NRGBA
	Subtle      color.NRGBA
	HexBg       string
	HexCard     string
	HexBorder   string
	HexAccent   string
	HexText     string
	HexSelected string
	HexMuted    string
	HexSubtle   string
}

func paletteForTheme(theme MultibootTheme) grubPalette {
	switch theme.ID {
	case "omarchy":
		return grubPalette{
			BgTop:       color.NRGBA{0x13, 0x16, 0x24, 0xFF},
			BgBottom:    color.NRGBA{0x0b, 0x0d, 0x16, 0xFF},
			Glow:        color.NRGBA{0x7d, 0xcf, 0xff, 0xFF},
			CardBg:      color.NRGBA{0x1a, 0x1e, 0x30, 0xE6},
			CardBorder:  color.NRGBA{0x2f, 0x37, 0x56, 0xFF},
			Accent:      color.NRGBA{0x7d, 0xcf, 0xff, 0xFF},
			AccentHi:    color.NRGBA{0xb4, 0xf9, 0xf8, 0xFF},
			SelectBg:    color.NRGBA{0x22, 0x30, 0x4c, 0xF0},
			Text:        color.NRGBA{0xc0, 0xca, 0xf5, 0xFF},
			Muted:       color.NRGBA{0x7a, 0x86, 0xb6, 0xFF},
			Subtle:      color.NRGBA{0x56, 0x5f, 0x89, 0xFF},
			HexBg:       "#0b0d16",
			HexCard:     "#1a1e30",
			HexBorder:   "#2f3756",
			HexAccent:   "#7dcfff",
			HexText:     "#c0caf5",
			HexSelected: "#ffffff",
			HexMuted:    "#7a86b6",
			HexSubtle:   "#565f89",
		}
	case "nord":
		return grubPalette{
			BgTop:       color.NRGBA{0x2e, 0x34, 0x40, 0xFF},
			BgBottom:    color.NRGBA{0x1f, 0x24, 0x2e, 0xFF},
			Glow:        color.NRGBA{0x88, 0xc0, 0xd0, 0xFF},
			CardBg:      color.NRGBA{0x36, 0x3e, 0x4d, 0xE6},
			CardBorder:  color.NRGBA{0x4c, 0x56, 0x6a, 0xFF},
			Accent:      color.NRGBA{0x88, 0xc0, 0xd0, 0xFF},
			AccentHi:    color.NRGBA{0x8f, 0xbc, 0xbb, 0xFF},
			SelectBg:    color.NRGBA{0x3d, 0x4e, 0x66, 0xF0},
			Text:        color.NRGBA{0xd8, 0xde, 0xe9, 0xFF},
			Muted:       color.NRGBA{0x9a, 0xa5, 0xb8, 0xFF},
			Subtle:      color.NRGBA{0x6c, 0x77, 0x8c, 0xFF},
			HexBg:       "#1f242e",
			HexCard:     "#363e4d",
			HexBorder:   "#4c566a",
			HexAccent:   "#88c0d0",
			HexText:     "#d8dee9",
			HexSelected: "#eceff4",
			HexMuted:    "#9aa5b8",
			HexSubtle:   "#6c778c",
		}
	case "catppuccin":
		return grubPalette{
			BgTop:       color.NRGBA{0x1e, 0x1e, 0x2e, 0xFF},
			BgBottom:    color.NRGBA{0x11, 0x11, 0x1b, 0xFF},
			Glow:        color.NRGBA{0xcb, 0xa6, 0xf7, 0xFF},
			CardBg:      color.NRGBA{0x26, 0x26, 0x3a, 0xE6},
			CardBorder:  color.NRGBA{0x45, 0x47, 0x5a, 0xFF},
			Accent:      color.NRGBA{0xcb, 0xa6, 0xf7, 0xFF},
			AccentHi:    color.NRGBA{0xf5, 0xc2, 0xe7, 0xFF},
			SelectBg:    color.NRGBA{0x39, 0x2e, 0x52, 0xF0},
			Text:        color.NRGBA{0xcd, 0xd6, 0xf4, 0xFF},
			Muted:       color.NRGBA{0xa6, 0xad, 0xc8, 0xFF},
			Subtle:      color.NRGBA{0x6c, 0x70, 0x86, 0xFF},
			HexBg:       "#11111b",
			HexCard:     "#26263a",
			HexBorder:   "#45475a",
			HexAccent:   "#cba6f7",
			HexText:     "#cdd6f4",
			HexSelected: "#ffffff",
			HexMuted:    "#a6adc8",
			HexSubtle:   "#6c7086",
		}
	case "gruvbox":
		return grubPalette{
			BgTop:       color.NRGBA{0x28, 0x28, 0x28, 0xFF},
			BgBottom:    color.NRGBA{0x1d, 0x20, 0x21, 0xFF},
			Glow:        color.NRGBA{0xfa, 0xbd, 0x2f, 0xFF},
			CardBg:      color.NRGBA{0x32, 0x30, 0x2f, 0xE6},
			CardBorder:  color.NRGBA{0x50, 0x49, 0x45, 0xFF},
			Accent:      color.NRGBA{0xfa, 0xbd, 0x2f, 0xFF},
			AccentHi:    color.NRGBA{0xfe, 0x80, 0x19, 0xFF},
			SelectBg:    color.NRGBA{0x4c, 0x3d, 0x28, 0xF0},
			Text:        color.NRGBA{0xeb, 0xdb, 0xb2, 0xFF},
			Muted:       color.NRGBA{0xbd, 0xae, 0x93, 0xFF},
			Subtle:      color.NRGBA{0x92, 0x83, 0x74, 0xFF},
			HexBg:       "#1d2021",
			HexCard:     "#32302f",
			HexBorder:   "#504945",
			HexAccent:   "#fabd2f",
			HexText:     "#ebdbb2",
			HexSelected: "#fbf1c7",
			HexMuted:    "#bdae93",
			HexSubtle:   "#928374",
		}
	case "classic":
		return grubPalette{
			BgTop:       color.NRGBA{0x16, 0x18, 0x1d, 0xFF},
			BgBottom:    color.NRGBA{0x0c, 0x0d, 0x10, 0xFF},
			Glow:        color.NRGBA{0xa0, 0xa8, 0xb8, 0xFF},
			CardBg:      color.NRGBA{0x1d, 0x20, 0x26, 0xE6},
			CardBorder:  color.NRGBA{0x3a, 0x40, 0x4c, 0xFF},
			Accent:      color.NRGBA{0xd8, 0xdc, 0xe4, 0xFF},
			AccentHi:    color.NRGBA{0xff, 0xff, 0xff, 0xFF},
			SelectBg:    color.NRGBA{0x34, 0x3a, 0x46, 0xF0},
			Text:        color.NRGBA{0xd8, 0xdc, 0xe4, 0xFF},
			Muted:       color.NRGBA{0x94, 0x9c, 0xaa, 0xFF},
			Subtle:      color.NRGBA{0x64, 0x6c, 0x7a, 0xFF},
			HexBg:       "#0c0d10",
			HexCard:     "#1d2026",
			HexBorder:   "#3a404c",
			HexAccent:   "#d8dce4",
			HexText:     "#d8dce4",
			HexSelected: "#ffffff",
			HexMuted:    "#949caa",
			HexSubtle:   "#646c7a",
		}
	default: // cinder
		return grubPalette{
			BgTop:       color.NRGBA{0x16, 0x17, 0x22, 0xFF},
			BgBottom:    color.NRGBA{0x0b, 0x0c, 0x12, 0xFF},
			Glow:        color.NRGBA{0xff, 0x6b, 0x2b, 0xFF},
			CardBg:      color.NRGBA{0x18, 0x1a, 0x26, 0xE6},
			CardBorder:  color.NRGBA{0x2c, 0x30, 0x44, 0xFF},
			Accent:      color.NRGBA{0xff, 0x6b, 0x2b, 0xFF},
			AccentHi:    color.NRGBA{0xff, 0xa8, 0x4c, 0xFF},
			SelectBg:    color.NRGBA{0x3b, 0x21, 0x1c, 0xF2},
			Text:        color.NRGBA{0xe6, 0xe9, 0xf2, 0xFF},
			Muted:       color.NRGBA{0x98, 0xa0, 0xb5, 0xFF},
			Subtle:      color.NRGBA{0x63, 0x6b, 0x82, 0xFF},
			HexBg:       "#0b0c12",
			HexCard:     "#181a26",
			HexBorder:   "#2c3044",
			HexAccent:   "#ff6b2b",
			HexText:     "#e6e9f2",
			HexSelected: "#ffffff",
			HexMuted:    "#98a0b5",
			HexSubtle:   "#636b82",
		}
	}
}

// buildGrubThemeAssets procedurally renders a crisp HiDPI GRUB2 gfxterm theme in pure Go stdlib.
// Zero prebuilt PNG blobs — we paint the ambient backdrop, flame emblem, and 9-slice menu pills right here on the fly.
func buildGrubThemeAssets(theme MultibootTheme, timeoutSec int) (grubThemeAssets, error) {
	pal := paletteForTheme(theme)
	files := make(map[string][]byte, 20)

	bgPNG, err := renderGrubBackgroundPNG(pal)
	if err != nil {
		return grubThemeAssets{}, fmt.Errorf("render GRUB background PNG: %w", err)
	}
	files["background.png"] = bgPNG

	if err := addNineSliceBox(files, "menu", pal.CardBg, pal.CardBorder, color.NRGBA{}, false); err != nil {
		return grubThemeAssets{}, err
	}
	if err := addNineSliceBox(files, "select", pal.SelectBg, pal.Accent, pal.Accent, true); err != nil {
		return grubThemeAssets{}, err
	}

	var b strings.Builder
	b.WriteString("# Cinderboot Graphical UEFI Theme (generated in pure Go)\n")
	b.WriteString("title-text: \"\"\n")
	b.WriteString("desktop-image: \"background.png\"\n")
	fmt.Fprintf(&b, "desktop-color: \"%s\"\n", pal.HexBg)
	b.WriteString("terminal-left: \"10%\"\n")
	b.WriteString("terminal-top: \"12%\"\n")
	b.WriteString("terminal-width: \"80%\"\n")
	b.WriteString("terminal-height: \"76%\"\n")
	b.WriteString("terminal-border: \"0\"\n\n")

	b.WriteString("+ label {\n")
	b.WriteString("  top = 14%\n")
	b.WriteString("  left = 0%\n")
	b.WriteString("  width = 100%\n")
	b.WriteString("  align = \"center\"\n")
	b.WriteString("  text = \"C I N D E R B O O T\"\n")
	fmt.Fprintf(&b, "  color = \"%s\"\n", pal.HexAccent)
	b.WriteString("}\n\n")

	b.WriteString("+ label {\n")
	b.WriteString("  top = 19%\n")
	b.WriteString("  left = 0%\n")
	b.WriteString("  width = 100%\n")
	b.WriteString("  align = \"center\"\n")
	fmt.Fprintf(&b, "  text = \"UEFI MULTI-DISTRO BOOT MANAGER  |  %s\"\n", strings.ToUpper(theme.Name))
	fmt.Fprintf(&b, "  color = \"%s\"\n", pal.HexMuted)
	b.WriteString("}\n\n")

	b.WriteString("+ boot_menu {\n")
	b.WriteString("  left = 18%\n")
	b.WriteString("  top = 25%\n")
	b.WriteString("  width = 64%\n")
	b.WriteString("  height = 53%\n")
	fmt.Fprintf(&b, "  item_color = \"%s\"\n", pal.HexText)
	fmt.Fprintf(&b, "  selected_item_color = \"%s\"\n", pal.HexSelected)
	b.WriteString("  item_height = 40\n")
	b.WriteString("  item_padding = 14\n")
	b.WriteString("  item_spacing = 8\n")
	b.WriteString("  icon_width = 0\n")
	b.WriteString("  icon_height = 0\n")
	b.WriteString("  item_icon_space = 0\n")
	b.WriteString("  menu_pixmap_style = \"menu_*.png\"\n")
	b.WriteString("  selected_item_pixmap_style = \"select_*.png\"\n")
	b.WriteString("  scrollbar = true\n")
	b.WriteString("  scrollbar_width = 6\n")
	b.WriteString("  scrollbar_thumb = \"select_*.png\"\n")
	b.WriteString("}\n\n")

	if timeoutSec > 0 {
		b.WriteString("+ progress_bar {\n")
		b.WriteString("  id = \"__timeout__\"\n")
		b.WriteString("  left = 18%\n")
		b.WriteString("  top = 82%\n")
		b.WriteString("  width = 64%\n")
		b.WriteString("  height = 20\n")
		b.WriteString("  show_text = true\n")
		b.WriteString("  text = \"Booting selected OS in %d seconds...\"\n")
		fmt.Fprintf(&b, "  text_color = \"%s\"\n", pal.HexSelected)
		fmt.Fprintf(&b, "  fg_color = \"%s\"\n", pal.HexAccent)
		fmt.Fprintf(&b, "  bg_color = \"%s\"\n", pal.HexCard)
		fmt.Fprintf(&b, "  border_color = \"%s\"\n", pal.HexBorder)
		b.WriteString("}\n\n")
	}

	b.WriteString("+ label {\n")
	b.WriteString("  top = 89%\n")
	b.WriteString("  left = 0%\n")
	b.WriteString("  width = 100%\n")
	b.WriteString("  align = \"center\"\n")
	b.WriteString("  text = \"Up/Down: Select   Enter: Boot   E: Edit Entry   C: GRUB Console\"\n")
	fmt.Fprintf(&b, "  color = \"%s\"\n", pal.HexSubtle)
	b.WriteString("}\n")

	return grubThemeAssets{
		ThemeTxt: b.String(),
		Files:    files,
	}, nil
}

// renderGrubBackgroundPNG renders a 1280x720 16:9 dark ambient backdrop with subtle glow,
// a top accent hairline, and a centered geometric flame emblem.
func renderGrubBackgroundPNG(pal grubPalette) ([]byte, error) {
	const (
		w = 1280
		h = 720
	)
	img := image.NewNRGBA(image.Rect(0, 0, w, h))

	// Ambient vertical gradient + soft radial accent glow centered behind the header.
	glowCX := float64(w) * 0.5
	glowCY := float64(h) * 0.14
	glowRX := float64(w) * 0.42
	glowRY := float64(h) * 0.34

	for y := 0; y < h; y++ {
		ty := float64(y) / float64(h-1)
		baseR := lerpF(float64(pal.BgTop.R), float64(pal.BgBottom.R), ty)
		baseG := lerpF(float64(pal.BgTop.G), float64(pal.BgBottom.G), ty)
		baseB := lerpF(float64(pal.BgTop.B), float64(pal.BgBottom.B), ty)

		dy := (float64(y) - glowCY) / glowRY
		dy2 := dy * dy
		rowOff := y * img.Stride

		for x := 0; x < w; x++ {
			dx := (float64(x) - glowCX) / glowRX
			dist2 := dx*dx + dy2
			r, g, b := baseR, baseG, baseB
			if dist2 < 1.0 {
				falloff := 1.0 - math.Sqrt(dist2)
				alpha := falloff * falloff * 0.16
				r = lerpF(r, float64(pal.Glow.R), alpha)
				g = lerpF(g, float64(pal.Glow.G), alpha)
				b = lerpF(b, float64(pal.Glow.B), alpha)
			}
			// Subtle 2px top accent bar across the screen edge.
			if y < 2 {
				edgeFade := 1.0 - math.Abs((float64(x)/float64(w-1))*2.0-1.0)
				a := 0.25 + 0.75*edgeFade
				r = lerpF(r, float64(pal.Accent.R), a)
				g = lerpF(g, float64(pal.Accent.G), a)
				b = lerpF(b, float64(pal.Accent.B), a)
			}
			p := rowOff + x*4
			img.Pix[p+0] = clampU8(r)
			img.Pix[p+1] = clampU8(g)
			img.Pix[p+2] = clampU8(b)
			img.Pix[p+3] = 0xFF
		}
	}

	// Render a crisp geometric Cinderboot flame emblem centered above the title (y ~ 26..84).
	drawFlameEmblem(img, w/2, 56, 26, pal.Accent, pal.AccentHi)

	return encodePNG(img)
}

func drawFlameEmblem(img *image.NRGBA, cx, cy, radius int, outer, inner color.NRGBA) {
	r := float64(radius)
	for y := cy - radius - 4; y <= cy+radius+4; y++ {
		if y < 0 || y >= img.Bounds().Dy() {
			continue
		}
		for x := cx - radius - 4; x <= cx+radius+4; x++ {
			if x < 0 || x >= img.Bounds().Dx() {
				continue
			}
			// Normalized coordinates with teardrop pinch toward the top tip.
			nx := float64(x-cx) / r
			ny := float64(y-cy) / r // -1 top, +1 bottom
			if ny < -1.15 || ny > 1.05 {
				continue
			}
			// Outer flame teardrop width envelope.
			t := (ny + 1.1) / 2.1 // 0 at tip, 1 at base
			if t <= 0 || t >= 1 {
				continue
			}
			halfW := 0.88 * math.Pow(t, 0.75) * math.Sqrt(math.Max(0, 1.0-math.Pow(t, 2.4)))
			// Gentle asymmetric flame curve.
			centerShift := 0.10 * math.Sin(t*math.Pi*1.3) * (1.0 - t)
			dist := math.Abs(nx-centerShift) - halfW
			if dist < 0.06 {
				cov := clamp01((0.06 - dist) / 0.12)
				col := outer
				// Bright inner core flame near lower center.
				coreNY := (ny - 0.18) / 0.58
				coreNX := (nx + 0.03) / 0.45
				coreDist := math.Sqrt(coreNX*coreNX + coreNY*coreNY)
				if coreDist < 1.0 {
					mix := clamp01((1.0 - coreDist) * 1.4)
					col = blendNRGBA(outer, inner, mix)
				}
				blendPixel(img, x, y, col, cov)
			}
		}
	}
}

// addNineSliceBox generates the 9 PNG slice files (<prefix>_c/n/s/e/w/nw/ne/sw/se.png)
// expected by GRUB2's styled box pixmap directives.
func addNineSliceBox(files map[string][]byte, prefix string, fill, border, leftBar color.NRGBA, accentLeft bool) error {
	const edge = 6
	const center = 8

	makeSlice := func(w, h int, fn func(x, y int) color.NRGBA) ([]byte, error) {
		im := image.NewNRGBA(image.Rect(0, 0, w, h))
		for y := 0; y < h; y++ {
			for x := 0; x < w; x++ {
				im.SetNRGBA(x, y, fn(x, y))
			}
		}
		return encodePNG(im)
	}

	var err error
	if files[prefix+"_c.png"], err = makeSlice(center, center, func(x, y int) color.NRGBA { return fill }); err != nil {
		return err
	}
	if files[prefix+"_n.png"], err = makeSlice(center, edge, func(x, y int) color.NRGBA {
		if y == 0 {
			return border
		}
		return fill
	}); err != nil {
		return err
	}
	if files[prefix+"_s.png"], err = makeSlice(center, edge, func(x, y int) color.NRGBA {
		if y == edge-1 {
			return border
		}
		return fill
	}); err != nil {
		return err
	}
	if files[prefix+"_w.png"], err = makeSlice(edge, center, func(x, y int) color.NRGBA {
		if accentLeft && x < 3 {
			return leftBar
		}
		if x == 0 {
			return border
		}
		return fill
	}); err != nil {
		return err
	}
	if files[prefix+"_e.png"], err = makeSlice(edge, center, func(x, y int) color.NRGBA {
		if x == edge-1 {
			return border
		}
		return fill
	}); err != nil {
		return err
	}

	// Rounded corner slices with 1px border (or accent cap on left edge when accentLeft is set).
	cornerFn := func(flipX, flipY bool) func(x, y int) color.NRGBA {
		return func(x, y int) color.NRGBA {
			lx := x
			ly := y
			if flipX {
				lx = edge - 1 - x
			}
			if flipY {
				ly = edge - 1 - y
			}
			// Distance from inner corner center (edge-1, edge-1)
			dx := float64(edge-1-lx) + 0.5
			dy := float64(edge-1-ly) + 0.5
			dist := math.Sqrt(dx*dx + dy*dy)
			r := float64(edge) - 0.5
			if dist > r {
				return color.NRGBA{}
			}
			if accentLeft && !flipX && x < 3 {
				return leftBar
			}
			if dist >= r-1.2 {
				return border
			}
			return fill
		}
	}

	if files[prefix+"_nw.png"], err = makeSlice(edge, edge, cornerFn(false, false)); err != nil {
		return err
	}
	if files[prefix+"_ne.png"], err = makeSlice(edge, edge, cornerFn(true, false)); err != nil {
		return err
	}
	if files[prefix+"_sw.png"], err = makeSlice(edge, edge, cornerFn(false, true)); err != nil {
		return err
	}
	if files[prefix+"_se.png"], err = makeSlice(edge, edge, cornerFn(true, true)); err != nil {
		return err
	}
	return nil
}

func encodePNG(img image.Image) ([]byte, error) {
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestSpeed}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

func lerpF(a, b, t float64) float64 {
	return a + (b-a)*t
}

func clamp01(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

func clampU8(v float64) uint8 {
	if v <= 0 {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(v + 0.5)
}

func blendNRGBA(a, b color.NRGBA, t float64) color.NRGBA {
	return color.NRGBA{
		R: clampU8(lerpF(float64(a.R), float64(b.R), t)),
		G: clampU8(lerpF(float64(a.G), float64(b.G), t)),
		B: clampU8(lerpF(float64(a.B), float64(b.B), t)),
		A: clampU8(lerpF(float64(a.A), float64(b.A), t)),
	}
}

func blendPixel(img *image.NRGBA, x, y int, c color.NRGBA, alpha float64) {
	if alpha <= 0 {
		return
	}
	p := y*img.Stride + x*4
	img.Pix[p+0] = clampU8(lerpF(float64(img.Pix[p+0]), float64(c.R), alpha))
	img.Pix[p+1] = clampU8(lerpF(float64(img.Pix[p+1]), float64(c.G), alpha))
	img.Pix[p+2] = clampU8(lerpF(float64(img.Pix[p+2]), float64(c.B), alpha))
	img.Pix[p+3] = 0xFF
}
