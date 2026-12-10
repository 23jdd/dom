package dom

import "strings"

func (s Style) Uppercase() Style   { return s.TextUppercase() }
func (s Style) Lowercase() Style   { return s.TextLowercase() }
func (s Style) Capitalize() Style  { return s.TextCapitalize() }
func (s Style) TextJustify() Style { return s.css("text-align", "justify") }
func (s Style) TextStart() Style   { return s.css("text-align", "start") }
func (s Style) TextEnd() Style     { return s.css("text-align", "end") }

type FontFamily struct{ css string }

func FontFamilies(names ...string) FontFamily {
	if len(names) == 0 {
		panic("dom: at least one font family is required")
	}
	parts := make([]string, len(names))
	for i, name := range names {
		if name == "" {
			panic("dom: empty font family")
		}
		parts[i] = cssString(name)
	}
	return FontFamily{strings.Join(parts, ", ")}
}
func (s Style) FontFamily(value FontFamily) Style {
	if value.css == "" {
		panic("dom: empty font family")
	}
	return s.css("font-family", value.css)
}
func (s Style) FontSans() Style  { return s.css("font-family", "ui-sans-serif, system-ui, sans-serif") }
func (s Style) FontSerif() Style { return s.css("font-family", "ui-serif, Georgia, serif") }
func (s Style) FontMono() Style  { return s.css("font-family", "ui-monospace, monospace") }
func (s Style) Leading(value float64) Style {
	if value < 0 {
		panic("dom: negative line height")
	}
	return s.css("line-height", number(value))
}
func (s Style) LineHeight(value DefiniteLength) Style { return s.positive("line-height", value) }
func (s Style) LeadingNone() Style                    { return s.Leading(1) }
func (s Style) LeadingTight() Style                   { return s.Leading(1.25) }
func (s Style) LeadingNormal() Style                  { return s.Leading(1.5) }
func (s Style) LeadingRelaxed() Style                 { return s.Leading(1.625) }
func (s Style) Tracking(value Length) Style           { return s.css("letter-spacing", value.String()) }
func (s Style) TrackingTight() Style                  { return s.Tracking(Ems(-.025)) }
func (s Style) TrackingNormal() Style                 { return s.Tracking(Px(0)) }
func (s Style) TrackingWide() Style                   { return s.Tracking(Ems(.025)) }
func (s Style) WordSpacing(value Length) Style        { return s.css("word-spacing", value.String()) }
func (s Style) TextIndent(value DefiniteLength) Style { return s.css("text-indent", value.String()) }
func (s Style) Italic() Style                         { return s.css("font-style", "italic") }
func (s Style) NotItalic() Style                      { return s.css("font-style", "normal") }
func (s Style) Underline() Style                      { return s.css("text-decoration-line", "underline") }
func (s Style) Overline() Style                       { return s.css("text-decoration-line", "overline") }
func (s Style) LineThrough() Style                    { return s.css("text-decoration-line", "line-through") }
func (s Style) NoUnderline() Style                    { return s.css("text-decoration-line", "none") }
func (s Style) DecorationColor(value Color) Style {
	return s.css("text-decoration-color", value.String())
}
func (s Style) DecorationThickness(value Length) Style {
	return s.positive("text-decoration-thickness", value)
}
func (s Style) UnderlineOffset(value Length) Style {
	return s.css("text-underline-offset", value.String())
}
func (s Style) LineClamp(lines int) Style {
	if lines < 1 {
		panic("dom: line clamp must be positive")
	}
	return s.css("display", "-webkit-box").css("-webkit-box-orient", "vertical").css("-webkit-line-clamp", number(float64(lines))).css("line-clamp", number(float64(lines))).OverflowHidden()
}
func (s Style) LineClampNone() Style {
	return s.css("-webkit-line-clamp", "unset").css("line-clamp", "none").css("-webkit-box-orient", "initial").css("display", "block").css("overflow", "visible")
}
func (s Style) Content(value string) Style    { return s.css("content", cssString(value)) }
func (s Style) CaretColor(value Color) Style  { return s.css("caret-color", value.String()) }
func (s Style) AccentColor(value Color) Style { return s.css("accent-color", value.String()) }
func (s Style) BreakWords() Style             { return s.css("overflow-wrap", "break-word") }
func (s Style) BreakAnywhere() Style          { return s.css("overflow-wrap", "anywhere") }
func (s Style) TextWrapBalance() Style        { return s.css("text-wrap", "balance") }
func (s Style) TextWrapPretty() Style         { return s.css("text-wrap", "pretty") }
func (s Style) TabSize(value int) Style {
	if value < 0 {
		panic("dom: negative tab size")
	}
	return s.css("tab-size", number(float64(value)))
}
