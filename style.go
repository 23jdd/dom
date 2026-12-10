package dom

import (
	"strconv"
	"strings"
)

func (e Style) Flex() Style           { return e.css("display", "flex") }
func (e Style) InlineFlex() Style     { return e.css("display", "inline-flex") }
func (e Style) Grid() Style           { return e.css("display", "grid") }
func (e Style) Block() Style          { return e.css("display", "block") }
func (e Style) Hidden() Style         { return e.css("display", "none") }
func (e Style) FlexCol() Style        { return e.css("flex-direction", "column") }
func (e Style) FlexRow() Style        { return e.css("flex-direction", "row") }
func (e Style) FlexColReverse() Style { return e.css("flex-direction", "column-reverse") }
func (e Style) FlexRowReverse() Style { return e.css("flex-direction", "row-reverse") }
func (e Style) FlexWrap() Style       { return e.css("flex-wrap", "wrap") }
func (e Style) FlexNowrap() Style     { return e.css("flex-wrap", "nowrap") }
func (e Style) Flex1() Style          { return e.css("flex", "1 1 0%") }
func (e Style) FlexAuto() Style       { return e.css("flex", "1 1 auto") }
func (e Style) FlexNone() Style       { return e.css("flex", "none") }
func (e Style) FlexGrow(value float64) Style {
	if value < 0 {
		panic("dom: negative flex grow")
	}
	return e.css("flex-grow", number(value))
}
func (e Style) FlexShrink(value float64) Style {
	if value < 0 {
		panic("dom: negative flex shrink")
	}
	return e.css("flex-shrink", number(value))
}
func (e Style) Basis(value Dimension) Style { return e.css("flex-basis", value.String()) }
func (e Style) ItemsCenter() Style          { return e.css("align-items", "center") }
func (e Style) ItemsStart() Style           { return e.css("align-items", "flex-start") }
func (e Style) ItemsEnd() Style             { return e.css("align-items", "flex-end") }
func (e Style) ItemsStretch() Style         { return e.css("align-items", "stretch") }
func (e Style) ItemsBaseline() Style        { return e.css("align-items", "baseline") }
func (e Style) JustifyCenter() Style        { return e.css("justify-content", "center") }
func (e Style) JustifyBetween() Style       { return e.css("justify-content", "space-between") }
func (e Style) JustifyStart() Style         { return e.css("justify-content", "flex-start") }
func (e Style) JustifyEnd() Style           { return e.css("justify-content", "flex-end") }
func (e Style) JustifyAround() Style        { return e.css("justify-content", "space-around") }
func (e Style) JustifyEvenly() Style        { return e.css("justify-content", "space-evenly") }
func (e Style) SelfCenter() Style           { return e.css("align-self", "center") }
func (e Style) SelfStart() Style            { return e.css("align-self", "flex-start") }
func (e Style) SelfEnd() Style              { return e.css("align-self", "flex-end") }
func (e Style) SelfStretch() Style          { return e.css("align-self", "stretch") }

func tracks(count int) string {
	if count < 1 {
		panic("dom: grid track count must be positive")
	}
	return "repeat(" + strconv.Itoa(count) + ", minmax(0, 1fr))"
}
func (e Style) GridCols(count int) Style { return e.css("grid-template-columns", tracks(count)) }
func (e Style) GridRows(count int) Style { return e.css("grid-template-rows", tracks(count)) }
func (e Style) ColSpan(count int) Style {
	if count < 1 {
		panic("dom: column span must be positive")
	}
	return e.css("grid-column", "span "+strconv.Itoa(count)+" / span "+strconv.Itoa(count))
}
func (e Style) RowSpan(count int) Style {
	if count < 1 {
		panic("dom: row span must be positive")
	}
	return e.css("grid-row", "span "+strconv.Itoa(count)+" / span "+strconv.Itoa(count))
}
func (e Style) ColSpanFull() Style { return e.css("grid-column", "1 / -1") }
func (e Style) RowSpanFull() Style { return e.css("grid-row", "1 / -1") }

func (e Style) positive(name string, value DefiniteLength) Style {
	validateNonnegative(value)
	return e.css(name, value.String())
}
func (e Style) Gap(value DefiniteLength) Style  { return e.positive("gap", value) }
func (e Style) GapX(value DefiniteLength) Style { return e.positive("column-gap", value) }
func (e Style) GapY(value DefiniteLength) Style { return e.positive("row-gap", value) }
func (e Style) P(value DefiniteLength) Style    { return e.positive("padding", value) }
func (e Style) Px(value DefiniteLength) Style   { return e.Pl(value).Pr(value) }
func (e Style) Py(value DefiniteLength) Style   { return e.Pt(value).Pb(value) }
func (e Style) Pt(value DefiniteLength) Style   { return e.positive("padding-top", value) }
func (e Style) Pr(value DefiniteLength) Style   { return e.positive("padding-right", value) }
func (e Style) Pb(value DefiniteLength) Style   { return e.positive("padding-bottom", value) }
func (e Style) Pl(value DefiniteLength) Style   { return e.positive("padding-left", value) }
func (e Style) M(value Dimension) Style         { return e.css("margin", value.String()) }
func (e Style) Mx(value Dimension) Style        { return e.Ml(value).Mr(value) }
func (e Style) My(value Dimension) Style        { return e.Mt(value).Mb(value) }
func (e Style) Mt(value Dimension) Style        { return e.css("margin-top", value.String()) }
func (e Style) Mr(value Dimension) Style        { return e.css("margin-right", value.String()) }
func (e Style) Mb(value Dimension) Style        { return e.css("margin-bottom", value.String()) }
func (e Style) Ml(value Dimension) Style        { return e.css("margin-left", value.String()) }
func (e Style) MxAuto() Style                   { return e.Mx(Auto()) }
func (e Style) MyAuto() Style                   { return e.My(Auto()) }

func (e Style) W(value Dimension) Style         { return e.css("width", value.String()) }
func (e Style) H(value Dimension) Style         { return e.css("height", value.String()) }
func (e Style) MinW(value DefiniteLength) Style { return e.positive("min-width", value) }
func (e Style) MinH(value DefiniteLength) Style { return e.positive("min-height", value) }
func (e Style) MaxW(value DefiniteLength) Style { return e.positive("max-width", value) }
func (e Style) MaxH(value DefiniteLength) Style { return e.positive("max-height", value) }
func (e Style) Size(value Dimension) Style      { return e.W(value).H(value) }
func (e Style) WFull() Style                    { return e.W(Percent(100)) }
func (e Style) HFull() Style                    { return e.H(Percent(100)) }
func (e Style) SizeFull() Style                 { return e.Size(Percent(100)) }
func (e Style) WAuto() Style                    { return e.W(Auto()) }
func (e Style) HAuto() Style                    { return e.H(Auto()) }
func (e Style) WScreen() Style                  { return e.W(Vw(100)) }
func (e Style) HScreen() Style                  { return e.H(Vh(100)) }
func (e Style) MaxWNone() Style                 { return e.css("max-width", "none") }
func (e Style) MaxHNone() Style                 { return e.css("max-height", "none") }
func (e Style) AspectRatio(value float64) Style {
	if value <= 0 {
		panic("dom: aspect ratio must be positive")
	}
	return e.css("aspect-ratio", number(value))
}
func (e Style) AspectSquare() Style { return e.AspectRatio(1) }
func (e Style) AspectVideo() Style  { return e.css("aspect-ratio", "16 / 9") }

func (e Style) Bg(value Color) Style                { return e.css("background-color", value.String()) }
func (e Style) TextColor(value Color) Style         { return e.css("color", value.String()) }
func (e Style) TextSize(value DefiniteLength) Style { return e.positive("font-size", value) }
func (e Style) FontWeight(value FontWeight) Style {
	if value < 1 || value > 1000 {
		panic("dom: font weight must be between 1 and 1000")
	}
	return e.css("font-weight", strconv.Itoa(int(value)))
}
func (e Style) FontNormal() Style   { return e.FontWeight(WeightNormal) }
func (e Style) FontMedium() Style   { return e.FontWeight(WeightMedium) }
func (e Style) FontSemibold() Style { return e.FontWeight(WeightSemibold) }
func (e Style) FontBold() Style     { return e.FontWeight(WeightBold) }
func (e Style) TextXS() Style       { return e.TextSize(Rem(0.75)) }
func (e Style) TextSM() Style       { return e.TextSize(Rem(0.875)) }
func (e Style) TextBase() Style     { return e.TextSize(Rem(1)) }
func (e Style) TextLG() Style       { return e.TextSize(Rem(1.125)) }
func (e Style) TextXL() Style       { return e.TextSize(Rem(1.25)) }
func (e Style) Text2XL() Style      { return e.TextSize(Rem(1.5)) }
func (e Style) TextCenter() Style   { return e.css("text-align", "center") }
func (e Style) TextLeft() Style     { return e.css("text-align", "left") }
func (e Style) TextRight() Style    { return e.css("text-align", "right") }
func (e Style) Truncate() Style {
	return e.OverflowHidden().css("text-overflow", "ellipsis").css("white-space", "nowrap")
}

func (e Style) Rounded(value DefiniteLength) Style { return e.positive("border-radius", value) }
func (e Style) RoundedNone() Style                 { return e.Rounded(Px(0)) }
func (e Style) RoundedXS() Style                   { return e.Rounded(Px(2)) }
func (e Style) RoundedSM() Style                   { return e.Rounded(Px(4)) }
func (e Style) RoundedMD() Style                   { return e.Rounded(Px(6)) }
func (e Style) RoundedLG() Style                   { return e.Rounded(Px(8)) }
func (e Style) RoundedXL() Style                   { return e.Rounded(Px(12)) }
func (e Style) Rounded2XL() Style                  { return e.Rounded(Px(16)) }
func (e Style) Rounded3XL() Style                  { return e.Rounded(Px(24)) }
func (e Style) RoundedFull() Style                 { return e.Rounded(Px(9999)) }
func (e Style) Border(value Length) Style          { return e.positive("border-width", value).BorderSolid() }
func (e Style) BorderColor(value Color) Style      { return e.css("border-color", value.String()) }
func (e Style) BorderSolid() Style                 { return e.css("border-style", "solid") }
func (e Style) BorderDashed() Style                { return e.css("border-style", "dashed") }
func (e Style) BorderDotted() Style                { return e.css("border-style", "dotted") }
func (e Style) BorderNone() Style                  { return e.css("border-style", "none") }
func (e Style) Border1() Style                     { return e.Border(Px(1)) }
func (e Style) Border2() Style                     { return e.Border(Px(2)) }

func (e Style) Shadow(shadows ...BoxShadow) Style {
	if len(shadows) == 0 {
		return e.ShadowNone()
	}
	values := make([]string, len(shadows))
	for i, shadow := range shadows {
		values[i] = shadow.String()
	}
	return e.css("box-shadow", strings.Join(values, ", "))
}
func (e Style) ShadowNone() Style { return e.css("box-shadow", "none") }
func (e Style) ShadowSM() Style {
	return e.Shadow(BoxShadow{OffsetY: Px(1), Blur: Px(2), Color: RGBA(0x0000000d)})
}
func (e Style) ShadowMD() Style {
	return e.Shadow(BoxShadow{OffsetY: Px(4), Blur: Px(6), Spread: Px(-1), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(2), Blur: Px(4), Spread: Px(-2), Color: RGBA(0x0000001a)})
}
func (e Style) ShadowLG() Style {
	return e.Shadow(BoxShadow{OffsetY: Px(10), Blur: Px(15), Spread: Px(-3), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(4), Blur: Px(6), Spread: Px(-4), Color: RGBA(0x0000001a)})
}
func (e Style) ShadowXL() Style {
	return e.Shadow(BoxShadow{OffsetY: Px(20), Blur: Px(25), Spread: Px(-5), Color: RGBA(0x0000001a)}, BoxShadow{OffsetY: Px(8), Blur: Px(10), Spread: Px(-6), Color: RGBA(0x0000001a)})
}

func (e Style) Relative() Style                   { return e.css("position", "relative") }
func (e Style) Absolute() Style                   { return e.css("position", "absolute") }
func (e Style) Fixed() Style                      { return e.css("position", "fixed") }
func (e Style) Sticky() Style                     { return e.css("position", "sticky") }
func (e Style) Inset(value Dimension) Style       { return e.css("inset", value.String()) }
func (e Style) Top(value Dimension) Style         { return e.css("top", value.String()) }
func (e Style) Right(value Dimension) Style       { return e.css("right", value.String()) }
func (e Style) Bottom(value Dimension) Style      { return e.css("bottom", value.String()) }
func (e Style) Left(value Dimension) Style        { return e.css("left", value.String()) }
func (e Style) ZIndex(value int) Style            { return e.css("z-index", strconv.Itoa(value)) }
func (e Style) Overflow(value OverflowMode) Style { return e.css("overflow", value.String()) }
func (e Style) OverflowHidden() Style             { return e.Overflow(OverflowHidden) }
func (e Style) OverflowAuto() Style               { return e.Overflow(OverflowAuto) }
func (e Style) OverflowScroll() Style             { return e.Overflow(OverflowScroll) }
func (e Style) Opacity(value float64) Style {
	number(value)
	if value < 0 {
		value = 0
	}
	if value > 1 {
		value = 1
	}
	return e.css("opacity", number(value))
}
func (e Style) Cursor(value CursorKind) Style { return e.css("cursor", value.String()) }
func (e Style) CursorPointer() Style          { return e.Cursor(CursorPointer) }
func (e Style) CursorDefault() Style          { return e.Cursor(CursorDefault) }
func (e Style) CursorNotAllowed() Style       { return e.Cursor(CursorNotAllowed) }
