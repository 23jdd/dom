package dom

func (s Style) EnabledStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":enabled"}, fn)
}
func (s Style) RequiredStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":required"}, fn)
}
func (s Style) ValidStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":valid"}, fn)
}
func (s Style) IndeterminateStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":indeterminate"}, fn)
}
func (s Style) GroupHover(fn func(Style) Style) Style {
	return s.nested(styleRule{template: ".go-dom-group:hover &"}, fn)
}
func (s Style) GroupFocusWithin(fn func(Style) Style) Style {
	return s.nested(styleRule{template: ".go-dom-group:focus-within &"}, fn)
}
func (s Style) PeerChecked(fn func(Style) Style) Style {
	return s.nested(styleRule{template: ".go-dom-peer:checked ~ &"}, fn)
}
func (s Style) PeerDisabled(fn func(Style) Style) Style {
	return s.nested(styleRule{template: ".go-dom-peer:disabled ~ &"}, fn)
}

// Pseudo-class and pseudo-element conditions use native CSS, not event listeners.
func (s Style) Hover(fn func(Style) Style) Style { return s.nested(styleRule{selector: ":hover"}, fn) }
func (s Style) FocusStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":focus"}, fn)
}
func (s Style) FocusVisible(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":focus-visible"}, fn)
}
func (s Style) FocusWithin(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":focus-within"}, fn)
}
func (s Style) Active(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":active"}, fn)
}
func (s Style) DisabledStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":disabled"}, fn)
}
func (s Style) CheckedStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":checked"}, fn)
}
func (s Style) InvalidStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":invalid"}, fn)
}
func (s Style) ReadOnlyStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":read-only"}, fn)
}
func (s Style) FirstChild(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":first-child"}, fn)
}
func (s Style) LastChild(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":last-child"}, fn)
}
func (s Style) Odd(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":nth-child(odd)"}, fn)
}
func (s Style) Even(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: ":nth-child(even)"}, fn)
}
func (s Style) Before(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: "::before"}, fn)
}
func (s Style) After(fn func(Style) Style) Style { return s.nested(styleRule{selector: "::after"}, fn) }
func (s Style) PlaceholderStyle(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: "::placeholder"}, fn)
}
func (s Style) Selection(fn func(Style) Style) Style {
	return s.nested(styleRule{selector: "::selection"}, fn)
}

type MediaQuery struct{ css string }

func ViewportMin(width Length) MediaQuery {
	validateNonnegative(width)
	return MediaQuery{"(min-width: " + width.String() + ")"}
}
func ViewportMax(width Length) MediaQuery {
	validateNonnegative(width)
	return MediaQuery{"(max-width: " + width.String() + ")"}
}
func MediaAnd(queries ...MediaQuery) MediaQuery {
	if len(queries) == 0 {
		panic("dom: empty media query")
	}
	var value string
	for i, query := range queries {
		if query.css == "" {
			panic("dom: empty media query")
		}
		if i > 0 {
			value += " and "
		}
		value += query.css
	}
	return MediaQuery{value}
}

var (
	DarkScheme    = MediaQuery{"(prefers-color-scheme: dark)"}
	LightScheme   = MediaQuery{"(prefers-color-scheme: light)"}
	ReducedMotion = MediaQuery{"(prefers-reduced-motion: reduce)"}
	Landscape     = MediaQuery{"(orientation: landscape)"}
	Portrait      = MediaQuery{"(orientation: portrait)"}
	PrintMedia    = MediaQuery{"print"}
)

func (s Style) Media(query MediaQuery, fn func(Style) Style) Style {
	if query.css == "" {
		panic("dom: empty media query")
	}
	return s.nested(styleRule{kind: "media", query: query.css}, fn)
}
func (s Style) SM(fn func(Style) Style) Style           { return s.Media(ViewportMin(Px(640)), fn) }
func (s Style) MD(fn func(Style) Style) Style           { return s.Media(ViewportMin(Px(768)), fn) }
func (s Style) LG(fn func(Style) Style) Style           { return s.Media(ViewportMin(Px(1024)), fn) }
func (s Style) XL(fn func(Style) Style) Style           { return s.Media(ViewportMin(Px(1280)), fn) }
func (s Style) XXL(fn func(Style) Style) Style          { return s.Media(ViewportMin(Px(1536)), fn) }
func (s Style) Dark(fn func(Style) Style) Style         { return s.Media(DarkScheme, fn) }
func (s Style) MotionReduce(fn func(Style) Style) Style { return s.Media(ReducedMotion, fn) }
func (s Style) ContainerInlineSize() Style              { return s.css("container-type", "inline-size") }
func (s Style) ContainerSize() Style                    { return s.css("container-type", "size") }
func (s Style) ContainerName(name string) Style         { return s.css("container-name", identifier(name)) }
func (s Style) ContainerMin(width Length, fn func(Style) Style) Style {
	return s.ContainerQuery("", width, true, fn)
}
func (s Style) ContainerMax(width Length, fn func(Style) Style) Style {
	return s.ContainerQuery("", width, false, fn)
}
func (s Style) ContainerQuery(name string, width Length, minimum bool, fn func(Style) Style) Style {
	validateNonnegative(width)
	query := ""
	if name != "" {
		query = identifier(name) + " "
	}
	if minimum {
		query += "(min-width: "
	} else {
		query += "(max-width: "
	}
	return s.nested(styleRule{kind: "container", query: query + width.String() + ")"}, fn)
}
