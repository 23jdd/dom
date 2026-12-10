package dom

import "strings"

type ClipShape struct{ css string }
type ClipPoint struct{ X, Y DefiniteLength }

func CircleClip(radius, x, y DefiniteLength) ClipShape {
	validateNonnegative(radius)
	return ClipShape{"circle(" + radius.String() + " at " + x.String() + " " + y.String() + ")"}
}
func InsetClip(top, right, bottom, left DefiniteLength) ClipShape {
	return ClipShape{"inset(" + top.String() + " " + right.String() + " " + bottom.String() + " " + left.String() + ")"}
}
func PolygonClip(points ...ClipPoint) ClipShape {
	if len(points) < 3 {
		panic("dom: polygon needs at least three points")
	}
	parts := make([]string, len(points))
	for i, point := range points {
		parts[i] = point.X.String() + " " + point.Y.String()
	}
	return ClipShape{"polygon(" + strings.Join(parts, ", ") + ")"}
}
func (s Style) BgBlend(value BlendMode) Style { return s.css("background-blend-mode", value.String()) }
func (s Style) ClipPath(value ClipShape) Style {
	if value.css == "" {
		return s.css("clip-path", "none")
	}
	return s.css("clip-path", value.css)
}

func imagesCSS(images []ImageValue) string {
	if len(images) == 0 {
		return "none"
	}
	parts := make([]string, len(images))
	for i, v := range images {
		parts[i] = v.String()
	}
	return strings.Join(parts, ", ")
}
func (s Style) BgImage(images ...ImageValue) Style {
	return s.css("background-image", imagesCSS(images))
}
func (s Style) BgCover() Style   { return s.css("background-size", "cover") }
func (s Style) BgContain() Style { return s.css("background-size", "contain") }
func (s Style) BgSize(x, y Dimension) Style {
	return s.css("background-size", x.String()+" "+y.String())
}
func (s Style) BgPosition(x, y DefiniteLength) Style {
	return s.css("background-position", x.String()+" "+y.String())
}
func (s Style) BgCenter() Style   { return s.css("background-position", "center") }
func (s Style) BgTop() Style      { return s.css("background-position", "top") }
func (s Style) BgRepeat() Style   { return s.css("background-repeat", "repeat") }
func (s Style) BgNoRepeat() Style { return s.css("background-repeat", "no-repeat") }
func (s Style) BgFixed() Style    { return s.css("background-attachment", "fixed") }
func (s Style) BgClipText() Style {
	return s.css("background-clip", "text").css("-webkit-background-clip", "text")
}
func (s Style) BgLinear(angle Angle) Style {
	return s.css("background-image", "linear-gradient("+angle.String()+", var(--dom-gradient-stops, var(--dom-gradient-from, transparent), var(--dom-gradient-to, transparent)))")
}
func (s Style) BgRadial() Style {
	return s.css("background-image", "radial-gradient(circle, var(--dom-gradient-stops, var(--dom-gradient-from, transparent), var(--dom-gradient-to, transparent)))")
}
func (s Style) GradientFrom(color Color) Style { return s.css("--dom-gradient-from", color.String()) }
func (s Style) GradientTo(color Color) Style   { return s.css("--dom-gradient-to", color.String()) }
func (s Style) GradientVia(color Color) Style {
	return s.css("--dom-gradient-via", color.String()).css("--dom-gradient-stops", "var(--dom-gradient-from, transparent), var(--dom-gradient-via), var(--dom-gradient-to, transparent)")
}
func (s Style) MaskImage(images ...ImageValue) Style {
	value := imagesCSS(images)
	return s.css("mask-image", value).css("-webkit-mask-image", value)
}
func (s Style) MaskCover() Style     { return s.css("mask-size", "cover") }
func (s Style) MaskContain() Style   { return s.css("mask-size", "contain") }
func (s Style) MaskCenter() Style    { return s.css("mask-position", "center") }
func (s Style) MaskNoRepeat() Style  { return s.css("mask-repeat", "no-repeat") }
func (s Style) MaskAlpha() Style     { return s.css("mask-mode", "alpha") }
func (s Style) MaskLuminance() Style { return s.css("mask-mode", "luminance") }
func (s Style) MaskAdd() Style       { return s.css("mask-composite", "add") }
func (s Style) MaskSubtract() Style  { return s.css("mask-composite", "subtract") }
func (s Style) MaskIntersect() Style { return s.css("mask-composite", "intersect") }
func (s Style) MaskExclude() Style   { return s.css("mask-composite", "exclude") }

func (s Style) Transform(operations ...TransformOp) Style {
	parts := make([]string, len(operations))
	for i, op := range operations {
		if op.transformCSS == "" {
			panic("dom: empty transform operation")
		}
		parts[i] = op.transformCSS
	}
	value := strings.Join(parts, " ")
	if value == "" {
		value = "none"
	}
	return s.css("transform", value)
}
func (s Style) Translate(x, y DefiniteLength) Style {
	return s.css("translate", x.String()+" "+y.String())
}
func (s Style) TranslateX(value DefiniteLength) Style {
	return s.css("--dom-translate-x", value.String()).css("translate", "var(--dom-translate-x, 0px) var(--dom-translate-y, 0px)")
}
func (s Style) TranslateY(value DefiniteLength) Style {
	return s.css("--dom-translate-y", value.String()).css("translate", "var(--dom-translate-x, 0px) var(--dom-translate-y, 0px)")
}
func (s Style) Rotate(value Angle) Style  { return s.css("rotate", value.String()) }
func (s Style) Scale(value float64) Style { return s.css("scale", number(value)) }
func (s Style) ScaleX(value float64) Style {
	return s.css("--dom-scale-x", number(value)).css("scale", "var(--dom-scale-x, 1) var(--dom-scale-y, 1)")
}
func (s Style) ScaleY(value float64) Style {
	return s.css("--dom-scale-y", number(value)).css("scale", "var(--dom-scale-x, 1) var(--dom-scale-y, 1)")
}
func (s Style) TransformOrigin(x, y DefiniteLength) Style {
	return s.css("transform-origin", x.String()+" "+y.String())
}
func (s Style) Perspective(value Length) Style {
	validateNonnegative(value)
	return s.css("perspective", value.String())
}
func (s Style) Transform3D() Style    { return s.css("transform-style", "preserve-3d") }
func (s Style) BackfaceHidden() Style { return s.css("backface-visibility", "hidden") }
func filtersCSS(filters []FilterOp) string {
	if len(filters) == 0 {
		return "none"
	}
	parts := make([]string, len(filters))
	for i, v := range filters {
		if v.filterCSS == "" {
			panic("dom: empty filter")
		}
		parts[i] = v.filterCSS
	}
	return strings.Join(parts, " ")
}
func (s Style) Filter(filters ...FilterOp) Style { return s.css("filter", filtersCSS(filters)) }
func (s Style) BackdropFilter(filters ...FilterOp) Style {
	value := filtersCSS(filters)
	return s.css("backdrop-filter", value).css("-webkit-backdrop-filter", value)
}
func (s Style) TextShadow(shadows ...TextShadow) Style {
	parts := make([]string, len(shadows))
	for i, v := range shadows {
		parts[i] = v.String()
	}
	value := strings.Join(parts, ", ")
	if value == "" {
		value = "none"
	}
	return s.css("text-shadow", value)
}
