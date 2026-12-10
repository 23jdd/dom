package dom

import (
	"fmt"
	"math"
	"strconv"
	"strings"
)

//go:generate go run ./internal/stylegen/main.go

// Dimension is a CSS length, percentage or auto. Its implementations are sealed
// so a string, color, or an unrelated value cannot become a dimension implicitly.
type Dimension interface {
	fmt.Stringer
	dimension()
}

// DefiniteLength excludes auto. Padding, gap, text size and corner radii require it.
type DefiniteLength interface {
	Dimension
	definiteLength()
}

// Length contains a length unit, never a percentage or auto. The zero value is 0px.
type Length struct{ css string }

func (Length) dimension()      {}
func (Length) definiteLength() {}
func (l Length) String() string {
	if l.css == "" {
		return "0px"
	}
	return l.css
}

// Percentage is a percentage of the property's reference size, not a raw ratio.
type Percentage struct{ value float64 }

func (Percentage) dimension()       {}
func (Percentage) definiteLength()  {}
func (p Percentage) String() string { return number(p.value) + "%" }

type autoDimension struct{}

func (autoDimension) dimension()     {}
func (autoDimension) String() string { return "auto" }
func Auto() Dimension                { return autoDimension{} }

func Px(value float64) Length  { return Length{number(value) + "px"} }
func Rem(value float64) Length { return Length{number(value) + "rem"} }

// Ems uses the current font size. Em() is reserved for the HTML element.
func Ems(value float64) Length         { return Length{number(value) + "em"} }
func Vw(value float64) Length          { return Length{number(value) + "vw"} }
func Vh(value float64) Length          { return Length{number(value) + "vh"} }
func Percent(value float64) Percentage { number(value); return Percentage{value} }

// Relative uses a fraction: Relative(0.5) is 50%, matching NSH's relative(0.5).
func Relative(value float64) Percentage { return Percent(value * 100) }
func number(value float64) string {
	if math.IsNaN(value) || math.IsInf(value, 0) {
		panic("dom: CSS numbers must be finite")
	}
	return strconv.FormatFloat(value, 'f', -1, 64)
}

// Color can only be built with validated constructors. Its zero value is transparent.
type Color struct{ colorCSS string }

func (c Color) String() string {
	if c.colorCSS == "" {
		return "transparent"
	}
	return c.colorCSS
}

// RGB accepts packed RRGGBB, e.g. RGB(0x2563eb).
func RGB(value uint32) Color {
	if value > 0xffffff {
		panic("dom: RGB requires 24 bits; use RGBA for 32-bit colors")
	}
	return Color{fmt.Sprintf("#%06x", value)}
}

// RGBA accepts packed RRGGBBAA, matching NSH's rgba constructor.
func RGBA(value uint32) Color { return Color{fmt.Sprintf("#%08x", value)} }

// Hex parses #RGB, #RGBA, #RRGGBB or #RRGGBBAA. Invalid input returns an error.
func Hex(value string) (Color, error) {
	if !strings.HasPrefix(value, "#") {
		return Color{}, fmt.Errorf("dom: hex color must start with #")
	}
	digits := value[1:]
	if len(digits) != 3 && len(digits) != 4 && len(digits) != 6 && len(digits) != 8 {
		return Color{}, fmt.Errorf("dom: invalid hex color length")
	}
	for _, r := range digits {
		if !(r >= '0' && r <= '9' || r >= 'a' && r <= 'f' || r >= 'A' && r <= 'F') {
			return Color{}, fmt.Errorf("dom: invalid hex color digit %q", r)
		}
	}
	return Color{strings.ToLower(value)}, nil
}

var (
	White       = RGB(0xffffff)
	Black       = RGB(0x000000)
	Transparent = RGBA(0x00000000)
	Red         = RGB(0xef4444)
	Green       = RGB(0x22c55e)
	Blue        = RGB(0x3b82f6)
	Gray        = RGB(0x6b7280)
)

// BoxShadow uses lengths for its geometry and a Color for its paint. Percentages,
// auto, and colors cannot be supplied where CSS requires length units.
type BoxShadow struct {
	OffsetX, OffsetY, Blur, Spread Length
	Color                          Color
	Inset                          bool
}

func (s BoxShadow) String() string {
	validateNonnegative(s.Blur)
	value := s.OffsetX.String() + " " + s.OffsetY.String() + " " + s.Blur.String() + " " + s.Spread.String() + " " + s.Color.String()
	if s.Inset {
		value = "inset " + value
	}
	return value
}

func validateNonnegative(value fmt.Stringer) {
	if strings.HasPrefix(value.String(), "-") {
		panic("dom: this CSS property requires a nonnegative length")
	}
}

type FontWeight uint16

const (
	WeightThin       FontWeight = 100
	WeightExtraLight FontWeight = 200
	WeightLight      FontWeight = 300
	WeightNormal     FontWeight = 400
	WeightMedium     FontWeight = 500
	WeightSemibold   FontWeight = 600
	WeightBold       FontWeight = 700
	WeightExtraBold  FontWeight = 800
	WeightBlack      FontWeight = 900
)

type OverflowMode uint8

const (
	OverflowVisible OverflowMode = iota
	OverflowHidden
	OverflowClip
	OverflowScroll
	OverflowAuto
)

func (v OverflowMode) String() string {
	values := [...]string{"visible", "hidden", "clip", "scroll", "auto"}
	if int(v) >= len(values) {
		panic("dom: invalid overflow mode")
	}
	return values[v]
}

type CursorKind uint8

const (
	CursorAuto CursorKind = iota
	CursorDefault
	CursorPointer
	CursorText
	CursorMove
	CursorNotAllowed
	CursorGrab
	CursorGrabbing
	CursorCrosshair
	CursorWait
	CursorNone
)

func (v CursorKind) String() string {
	values := [...]string{"auto", "default", "pointer", "text", "move", "not-allowed", "grab", "grabbing", "crosshair", "wait", "none"}
	if int(v) >= len(values) {
		panic("dom: invalid cursor kind")
	}
	return values[v]
}
