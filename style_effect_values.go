package dom

import (
	"fmt"
	"strings"
	"unicode"
)

func identifier(value string) string {
	if value == "" {
		panic("dom: empty CSS identifier")
	}
	for i, r := range value {
		if !(r == '_' || r == '-' || r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || i > 0 && r >= '0' && r <= '9') {
			panic("dom: invalid CSS identifier")
		}
	}
	if value == "-" {
		panic("dom: invalid CSS identifier")
	}
	if len(value) > 1 && value[0] == '-' && value[1] >= '0' && value[1] <= '9' {
		panic("dom: invalid CSS identifier")
	}
	switch value {
	case "none", "normal", "initial", "inherit", "unset", "revert", "revert-layer", "default":
		panic("dom: reserved CSS identifier")
	}
	return value
}
func cssString(value string) string {
	var out strings.Builder
	out.WriteByte('"')
	for _, r := range value {
		switch {
		case r == 0:
			out.WriteRune('\ufffd')
		case r == '"' || r == '\\':
			out.WriteByte('\\')
			out.WriteRune(r)
		case unicode.IsControl(r):
			fmt.Fprintf(&out, "\\%x ", r)
		default:
			out.WriteRune(r)
		}
	}
	out.WriteByte('"')
	return out.String()
}

type Angle struct{ angleCSS string }

func (a Angle) String() string {
	if a.angleCSS == "" {
		return "0deg"
	}
	return a.angleCSS
}
func Deg(value float64) Angle  { return Angle{number(value) + "deg"} }
func Rad(value float64) Angle  { return Angle{number(value) + "rad"} }
func Turn(value float64) Angle { return Angle{number(value) + "turn"} }
func Ch(value float64) Length  { return Length{number(value) + "ch"} }
func Dvh(value float64) Length { return Length{number(value) + "dvh"} }
func Dvw(value float64) Length { return Length{number(value) + "dvw"} }
func Svh(value float64) Length { return Length{number(value) + "svh"} }
func Lvh(value float64) Length { return Length{number(value) + "lvh"} }

type calculatedLength struct{ css string }

func (calculatedLength) dimension()       {}
func (calculatedLength) definiteLength()  {}
func (v calculatedLength) String() string { return v.css }
func CalcAdd(a, b DefiniteLength) DefiniteLength {
	return calculatedLength{"calc(" + a.String() + " + " + b.String() + ")"}
}
func CalcSub(a, b DefiniteLength) DefiniteLength {
	return calculatedLength{"calc(" + a.String() + " - " + b.String() + ")"}
}
func ClampLength(minimum, preferred, maximum DefiniteLength) DefiniteLength {
	return calculatedLength{"clamp(" + minimum.String() + ", " + preferred.String() + ", " + maximum.String() + ")"}
}
func lengthFunction(name string, values []DefiniteLength) DefiniteLength {
	if len(values) == 0 {
		panic("dom: length function requires values")
	}
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = value.String()
	}
	return calculatedLength{name + "(" + strings.Join(parts, ", ") + ")"}
}
func MinLength(values ...DefiniteLength) DefiniteLength { return lengthFunction("min", values) }
func MaxLength(values ...DefiniteLength) DefiniteLength { return lengthFunction("max", values) }
func HSL(hue Angle, saturation, lightness Percentage) Color {
	return HSLA(hue, saturation, lightness, 1)
}
func HSLA(hue Angle, saturation, lightness Percentage, alpha float64) Color {
	if saturation.value < 0 || saturation.value > 100 || lightness.value < 0 || lightness.value > 100 || alpha < 0 || alpha > 1 {
		panic("dom: invalid HSL color")
	}
	return Color{"hsl(" + hue.String() + " " + saturation.String() + " " + lightness.String() + " / " + number(alpha) + ")"}
}

var CurrentColor = Color{"currentColor"}

type ImageValue struct{ imageCSS string }

func (v ImageValue) String() string {
	if v.imageCSS == "" {
		return "none"
	}
	return v.imageCSS
}
func URLImage(url string) ImageValue { return ImageValue{"url(" + cssString(url) + ")"} }

type ColorStop struct {
	color    Color
	position DefiniteLength
}

func Stop(color Color) ColorStop { return ColorStop{color: color} }
func StopAt(color Color, position DefiniteLength) ColorStop {
	return ColorStop{color: color, position: position}
}
func colorStops(stops []ColorStop) string {
	if len(stops) < 2 {
		panic("dom: a gradient requires at least two color stops")
	}
	parts := make([]string, len(stops))
	for i, stop := range stops {
		parts[i] = stop.color.String()
		if stop.position != nil {
			parts[i] += " " + stop.position.String()
		}
	}
	return strings.Join(parts, ", ")
}
func LinearGradient(angle Angle, stops ...ColorStop) ImageValue {
	return ImageValue{"linear-gradient(" + angle.String() + ", " + colorStops(stops) + ")"}
}
func RepeatingLinearGradient(angle Angle, stops ...ColorStop) ImageValue {
	return ImageValue{"repeating-linear-gradient(" + angle.String() + ", " + colorStops(stops) + ")"}
}
func RadialGradient(stops ...ColorStop) ImageValue {
	return ImageValue{"radial-gradient(circle, " + colorStops(stops) + ")"}
}
func RadialGradientAt(x, y DefiniteLength, stops ...ColorStop) ImageValue {
	return ImageValue{"radial-gradient(circle at " + x.String() + " " + y.String() + ", " + colorStops(stops) + ")"}
}

type AngularStop struct {
	color Color
	angle Angle
}

func ConicStop(color Color, at Angle) AngularStop { return AngularStop{color, at} }
func ConicGradient(from Angle, stops ...AngularStop) ImageValue {
	if len(stops) < 2 {
		panic("dom: a gradient requires at least two color stops")
	}
	parts := make([]string, len(stops))
	for i, stop := range stops {
		parts[i] = stop.color.String() + " " + stop.angle.String()
	}
	return ImageValue{"conic-gradient(from " + from.String() + ", " + strings.Join(parts, ", ") + ")"}
}

type TransformOp struct{ transformCSS string }

func Translate(x, y DefiniteLength) TransformOp {
	return TransformOp{"translate(" + x.String() + ", " + y.String() + ")"}
}
func TranslateX(x DefiniteLength) TransformOp { return TransformOp{"translateX(" + x.String() + ")"} }
func TranslateY(y DefiniteLength) TransformOp { return TransformOp{"translateY(" + y.String() + ")"} }
func Rotate(angle Angle) TransformOp          { return TransformOp{"rotate(" + angle.String() + ")"} }
func RotateX(angle Angle) TransformOp         { return TransformOp{"rotateX(" + angle.String() + ")"} }
func RotateY(angle Angle) TransformOp         { return TransformOp{"rotateY(" + angle.String() + ")"} }
func Scale2D(x, y float64) TransformOp {
	return TransformOp{"scale(" + number(x) + ", " + number(y) + ")"}
}
func Skew(x, y Angle) TransformOp { return TransformOp{"skew(" + x.String() + ", " + y.String() + ")"} }
func PerspectiveOp(value Length) TransformOp {
	validateNonnegative(value)
	return TransformOp{"perspective(" + value.String() + ")"}
}

type TextShadow struct {
	OffsetX, OffsetY, Blur Length
	Color                  Color
}

func (s TextShadow) String() string {
	validateNonnegative(s.Blur)
	return s.OffsetX.String() + " " + s.OffsetY.String() + " " + s.Blur.String() + " " + s.Color.String()
}

type FilterOp struct{ filterCSS string }

func Blur(value Length) FilterOp {
	validateNonnegative(value)
	return FilterOp{"blur(" + value.String() + ")"}
}
func filterNumber(name string, value float64) FilterOp {
	if value < 0 {
		panic("dom: filter amount must be nonnegative")
	}
	return FilterOp{name + "(" + number(value) + ")"}
}
func Brightness(value float64) FilterOp    { return filterNumber("brightness", value) }
func Contrast(value float64) FilterOp      { return filterNumber("contrast", value) }
func Saturate(value float64) FilterOp      { return filterNumber("saturate", value) }
func Grayscale(value float64) FilterOp     { return filterNumber("grayscale", value) }
func Sepia(value float64) FilterOp         { return filterNumber("sepia", value) }
func Invert(value float64) FilterOp        { return filterNumber("invert", value) }
func HueRotate(value Angle) FilterOp       { return FilterOp{"hue-rotate(" + value.String() + ")"} }
func DropShadow(value TextShadow) FilterOp { return FilterOp{"drop-shadow(" + value.String() + ")"} }

type GridTrack struct {
	css                string
	flexible, repeated bool
}

func FixedTrack(value DefiniteLength) GridTrack {
	validateNonnegative(value)
	return GridTrack{css: value.String()}
}
func Fr(value float64) GridTrack {
	if value <= 0 {
		panic("dom: fr must be positive")
	}
	return GridTrack{css: number(value) + "fr", flexible: true}
}
func AutoTrack() GridTrack       { return GridTrack{css: "auto"} }
func MinContentTrack() GridTrack { return GridTrack{css: "min-content"} }
func MaxContentTrack() GridTrack { return GridTrack{css: "max-content"} }
func MinMax(minimum, maximum GridTrack) GridTrack {
	if minimum.css == "" || maximum.css == "" || minimum.flexible || minimum.repeated || maximum.repeated {
		panic("dom: invalid minmax tracks")
	}
	return GridTrack{css: "minmax(" + minimum.css + ", " + maximum.css + ")"}
}
func gridTrackList(tracks []GridTrack) string {
	if len(tracks) == 0 {
		return "none"
	}
	parts := make([]string, len(tracks))
	for i, track := range tracks {
		if track.css == "" {
			panic("dom: empty grid track")
		}
		parts[i] = track.css
	}
	return strings.Join(parts, " ")
}
func RepeatTracks(count int, tracks ...GridTrack) GridTrack {
	if count < 1 || len(tracks) == 0 {
		panic("dom: invalid grid repeat")
	}
	for _, track := range tracks {
		if track.repeated {
			panic("dom: nested grid repeat")
		}
	}
	return GridTrack{css: fmt.Sprintf("repeat(%d, %s)", count, gridTrackList(tracks)), repeated: true}
}
func AutoFitTracks(minimum Length) GridTrack {
	validateNonnegative(minimum)
	return GridTrack{css: "repeat(auto-fit, minmax(" + minimum.String() + ", 1fr))", repeated: true}
}
