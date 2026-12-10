package dom

import "strings"

type declaration struct{ name, value string }
type styleRule struct {
	selector, query, kind string
	template              string
	style                 Style
}

// Style is an immutable typed style value. Copies and derived styles are independent.
// The same methods are available on Element; Apply attaches a reusable Style.
type Style struct {
	declarations []declaration
	rules        []styleRule
	animations   []Keyframes
}

func Styles() Style { return Style{} }
func (s Style) css(name, value string) Style {
	declarations := make([]declaration, 0, len(s.declarations)+1)
	for _, d := range s.declarations {
		if d.name != name {
			declarations = append(declarations, d)
		}
	}
	s.declarations = append(declarations, declaration{name, value})
	return s
}

// UnsafeCSS explicitly opts out of value validation for a CSS property.
func (s Style) UnsafeCSS(name, value string) Style { return s.css(name, value) }
func (s Style) Apply(other Style) Style {
	for _, d := range other.declarations {
		s = s.css(d.name, d.value)
	}
	s.rules = append(append([]styleRule(nil), s.rules...), other.rules...)
	s.animations = append(append([]Keyframes(nil), s.animations...), other.animations...)
	return s
}
func (s Style) StyleWith(fn func(Style) Style) Style {
	if fn == nil {
		panic("dom: nil style callback")
	}
	return fn(s)
}
func (s Style) StyleWhen(condition bool, fn func(Style) Style) Style {
	if condition {
		return s.StyleWith(fn)
	}
	return s
}
func (s Style) nested(rule styleRule, fn func(Style) Style) Style {
	if fn == nil {
		panic("dom: nil style callback")
	}
	rule.style = fn(Styles())
	s.rules = append(append([]styleRule(nil), s.rules...), rule)
	return s
}
func (s Style) declarationsCSS() string {
	var out strings.Builder
	for _, d := range s.declarations {
		out.WriteString(d.name)
		out.WriteByte(':')
		out.WriteString(d.value)
		out.WriteByte(';')
	}
	return out.String()
}
func (s Style) render(selector string) string {
	var out strings.Builder
	seen := map[string]bool{}
	var definitions func(Style)
	definitions = func(style Style) {
		for _, animation := range style.animations {
			if !seen[animation.name] {
				seen[animation.name] = true
				out.WriteString(animation.css)
			}
		}
		for _, rule := range style.rules {
			definitions(rule.style)
		}
	}
	definitions(s)
	out.WriteString(s.renderRules(selector))
	return out.String()
}
func (s Style) renderRules(selector string) string {
	var out strings.Builder
	if len(s.declarations) > 0 {
		out.WriteString(selector + "{" + s.declarationsCSS() + "}")
	}
	for _, rule := range s.rules {
		if rule.kind != "" {
			out.WriteString("@" + rule.kind + " " + rule.query + "{")
		}
		childSelector := selector + rule.selector
		if rule.template != "" {
			childSelector = strings.ReplaceAll(rule.template, "&", selector)
		}
		out.WriteString(rule.style.renderRules(childSelector))
		if rule.kind != "" {
			out.WriteByte('}')
		}
	}
	return out.String()
}
