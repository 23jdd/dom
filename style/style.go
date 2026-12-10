//go:build js && wasm

// Package style attaches external or inline CSS to the current document.
package style

import "github.com/23jdd/dom"

// From attaches a stylesheet URL. The server must serve it as text/css.
// The returned link can use On("load", ...) and On("error", ...) or Remove().
func From(url string) dom.Element {
	link := dom.Link().Attr("rel", "stylesheet").Href(url)
	dom.Head().Children(link)
	return link
}

// FromString attaches CSS source. Remove the returned node to unload it.
func FromString(css string) dom.Element {
	node := dom.StyleTag().Text(css)
	dom.Head().Children(node)
	return node
}
