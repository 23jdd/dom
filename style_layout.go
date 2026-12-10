package dom

import "strconv"

func (s Style) Visible() Style            { return s.Visibility(VisibilityVisible) }
func (s Style) Invisible() Style          { return s.Visibility(VisibilityHidden) }
func (s Style) Inline() Style             { return s.css("display", "inline") }
func (s Style) InlineBlock() Style        { return s.css("display", "inline-block") }
func (s Style) FlowRoot() Style           { return s.css("display", "flow-root") }
func (s Style) Static() Style             { return s.css("position", "static") }
func (s Style) ContentCenter() Style      { return s.css("align-content", "center") }
func (s Style) ContentBetween() Style     { return s.css("align-content", "space-between") }
func (s Style) ContentStart() Style       { return s.css("align-content", "flex-start") }
func (s Style) ContentEnd() Style         { return s.css("align-content", "flex-end") }
func (s Style) ContentStretch() Style     { return s.css("align-content", "stretch") }
func (s Style) JustifyItemsCenter() Style { return s.css("justify-items", "center") }
func (s Style) JustifyItemsStart() Style  { return s.css("justify-items", "start") }
func (s Style) JustifyItemsEnd() Style    { return s.css("justify-items", "end") }
func (s Style) JustifySelfCenter() Style  { return s.css("justify-self", "center") }
func (s Style) JustifySelfStart() Style   { return s.css("justify-self", "start") }
func (s Style) JustifySelfEnd() Style     { return s.css("justify-self", "end") }
func (s Style) Isolation() Style          { return s.css("isolation", "isolate") }
func (s Style) OverscrollContain() Style  { return s.css("overscroll-behavior", "contain") }
func (s Style) OverscrollNone() Style     { return s.css("overscroll-behavior", "none") }
func (s Style) TouchNone() Style          { return s.css("touch-action", "none") }
func (s Style) TouchManipulation() Style  { return s.css("touch-action", "manipulation") }
func (s Style) TableFixed() Style         { return s.css("table-layout", "fixed") }
func (s Style) BorderCollapse() Style     { return s.css("border-collapse", "collapse") }
func (s Style) BorderSeparate() Style     { return s.css("border-collapse", "separate") }
func (s Style) ListNone() Style           { return s.css("list-style-type", "none") }
func (s Style) ListDisc() Style           { return s.css("list-style-type", "disc") }
func (s Style) ListDecimal() Style        { return s.css("list-style-type", "decimal") }

func (s Style) GridTemplateColumns(tracks ...GridTrack) Style {
	return s.css("grid-template-columns", gridTrackList(tracks))
}
func (s Style) GridTemplateRows(tracks ...GridTrack) Style {
	return s.css("grid-template-rows", gridTrackList(tracks))
}
func (s Style) GridAutoCols(track GridTrack) Style {
	if track.repeated {
		panic("dom: auto tracks cannot use repeat")
	}
	return s.css("grid-auto-columns", gridTrackList([]GridTrack{track}))
}
func (s Style) GridAutoRows(track GridTrack) Style {
	if track.repeated {
		panic("dom: auto tracks cannot use repeat")
	}
	return s.css("grid-auto-rows", gridTrackList([]GridTrack{track}))
}
func gridLine(value int) string {
	if value == 0 {
		panic("dom: grid lines cannot be zero")
	}
	return strconv.Itoa(value)
}
func (s Style) ColStart(line int) Style { return s.css("grid-column-start", gridLine(line)) }
func (s Style) ColEnd(line int) Style   { return s.css("grid-column-end", gridLine(line)) }
func (s Style) RowStart(line int) Style { return s.css("grid-row-start", gridLine(line)) }
func (s Style) RowEnd(line int) Style   { return s.css("grid-row-end", gridLine(line)) }
func (s Style) Order(value int) Style   { return s.css("order", strconv.Itoa(value)) }
func (s Style) ObjectPosition(x, y DefiniteLength) Style {
	return s.css("object-position", x.String()+" "+y.String())
}
func (s Style) OverflowX(value OverflowMode) Style { return s.css("overflow-x", value.String()) }
func (s Style) OverflowY(value OverflowMode) Style { return s.css("overflow-y", value.String()) }
func (s Style) OverflowXAuto() Style               { return s.OverflowX(OverflowAuto) }
func (s Style) OverflowYAuto() Style               { return s.OverflowY(OverflowAuto) }
func (s Style) Outline(value Length) Style {
	return s.positive("outline-width", value).css("outline-style", "solid")
}
func (s Style) OutlineColor(value Color) Style   { return s.css("outline-color", value.String()) }
func (s Style) OutlineOffset(value Length) Style { return s.css("outline-offset", value.String()) }
func (s Style) OutlineNone() Style               { return s.css("outline-style", "none") }
func (s Style) BorderT(value Length) Style {
	return s.positive("border-top-width", value).css("border-top-style", "solid")
}
func (s Style) BorderR(value Length) Style {
	return s.positive("border-right-width", value).css("border-right-style", "solid")
}
func (s Style) BorderB(value Length) Style {
	return s.positive("border-bottom-width", value).css("border-bottom-style", "solid")
}
func (s Style) BorderL(value Length) Style {
	return s.positive("border-left-width", value).css("border-left-style", "solid")
}
func (s Style) BorderTColor(value Color) Style      { return s.css("border-top-color", value.String()) }
func (s Style) BorderRColor(value Color) Style      { return s.css("border-right-color", value.String()) }
func (s Style) BorderBColor(value Color) Style      { return s.css("border-bottom-color", value.String()) }
func (s Style) BorderLColor(value Color) Style      { return s.css("border-left-color", value.String()) }
func (s Style) RoundedT(value DefiniteLength) Style { return s.RoundedTL(value).RoundedTR(value) }
func (s Style) RoundedB(value DefiniteLength) Style { return s.RoundedBL(value).RoundedBR(value) }
func (s Style) RoundedTL(value DefiniteLength) Style {
	return s.positive("border-top-left-radius", value)
}
func (s Style) RoundedTR(value DefiniteLength) Style {
	return s.positive("border-top-right-radius", value)
}
func (s Style) RoundedBL(value DefiniteLength) Style {
	return s.positive("border-bottom-left-radius", value)
}
func (s Style) RoundedBR(value DefiniteLength) Style {
	return s.positive("border-bottom-right-radius", value)
}
func (s Style) Ps(value DefiniteLength) Style            { return s.positive("padding-inline-start", value) }
func (s Style) Pe(value DefiniteLength) Style            { return s.positive("padding-inline-end", value) }
func (s Style) Ms(value Dimension) Style                 { return s.css("margin-inline-start", value.String()) }
func (s Style) Me(value Dimension) Style                 { return s.css("margin-inline-end", value.String()) }
func (s Style) ScrollMargin(value Length) Style          { return s.css("scroll-margin", value.String()) }
func (s Style) ScrollPadding(value DefiniteLength) Style { return s.positive("scroll-padding", value) }
func (s Style) WHalf() Style                             { return s.W(Percent(50)) }
func (s Style) WThird() Style                            { return s.W(Relative(1.0 / 3)) }
func (s Style) WTwoThirds() Style                        { return s.W(Relative(2.0 / 3)) }
func (s Style) WFit() Style                              { return s.css("width", "fit-content") }
func (s Style) HFit() Style                              { return s.css("height", "fit-content") }
func (s Style) WMin() Style                              { return s.css("width", "min-content") }
func (s Style) WMax() Style                              { return s.css("width", "max-content") }
