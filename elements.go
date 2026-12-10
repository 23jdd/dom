//go:build js && wasm

package dom

func Div() Element      { return Create("div") }
func Span() Element     { return Create("span") }
func A() Element        { return Create("a") }
func Image() Element    { return Create("img") }
func Button() Element   { return Create("button") }
func Input() Element    { return Create("input") }
func Textarea() Element { return Create("textarea") }
func Label() Element    { return Create("label") }
func Form() Element     { return Create("form") }
func Select() Element   { return Create("select") }
func Option() Element   { return Create("option") }
func P() Element        { return Create("p") }
func H1() Element       { return Create("h1") }
func H2() Element       { return Create("h2") }
func H3() Element       { return Create("h3") }
func H4() Element       { return Create("h4") }
func H5() Element       { return Create("h5") }
func H6() Element       { return Create("h6") }
func Header() Element   { return Create("header") }
func Footer() Element   { return Create("footer") }
func Main() Element     { return Create("main") }
func Nav() Element      { return Create("nav") }
func Section() Element  { return Create("section") }
func Article() Element  { return Create("article") }
func Aside() Element    { return Create("aside") }
func Ul() Element       { return Create("ul") }
func Ol() Element       { return Create("ol") }
func Li() Element       { return Create("li") }
func Table() Element    { return Create("table") }
func Thead() Element    { return Create("thead") }
func Tbody() Element    { return Create("tbody") }
func Tfoot() Element    { return Create("tfoot") }
func Tr() Element       { return Create("tr") }
func Th() Element       { return Create("th") }
func Td() Element       { return Create("td") }
func Br() Element       { return Create("br") }
func Hr() Element       { return Create("hr") }
func Pre() Element      { return Create("pre") }
func Code() Element     { return Create("code") }
func Strong() Element   { return Create("strong") }
func Em() Element       { return Create("em") }
func Small() Element    { return Create("small") }
func Canvas() Element   { return Create("canvas") }
func Video() Element    { return Create("video") }
func Audio() Element    { return Create("audio") }
func Source() Element   { return Create("source") }
func Iframe() Element   { return Create("iframe") }
func Dialog() Element   { return Create("dialog") }
func Details() Element  { return Create("details") }
func Summary() Element  { return Create("summary") }
func Style() Element    { return Create("style") }
func Link() Element     { return Create("link") }
func Svg() Element      { return CreateNS("http://www.w3.org/2000/svg", "svg") }
func Path() Element     { return CreateNS("http://www.w3.org/2000/svg", "path") }
