//go:build !js || !wasm

package dom

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Compile against the actual wasm API: rejected calls must fail type checking,
// rather than being accepted and ignored by the browser's CSS parser.
func TestStyleAPITypeSafety(t *testing.T) {
	cases := []struct{ name, expression, diagnostic string }{
		{"valid chain", `e.Flex().FlexCol().P6().Px4().Gap4().WFull().MaxW(dom.Px(640)).H(dom.Auto()).Bg(dom.RGB(0x2563eb)).TextColor(dom.White).RoundedXL().ShadowMD().CursorPointer().OverflowAuto().FontSemibold()`, ""},
		{"valid custom values", `e.P(dom.Rem(1)).M(dom.Auto()).W(dom.Percent(50)).TextSize(dom.Px(17)).Rounded(dom.Px(12)).Border(dom.Px(1)).Shadow(dom.BoxShadow{OffsetY: dom.Px(4), Blur: dom.Px(12), Color: dom.RGBA(0x00000014)})`, ""},
		{"typed variants and effects", `e.Apply(dom.Styles().P4().Hover(func(s dom.Style) dom.Style { return s.Bg(dom.Blue) }).MD(func(s dom.Style) dom.Style { return s.GridCols(3) })).BgImage(dom.LinearGradient(dom.Deg(90),dom.Stop(dom.Blue),dom.Stop(dom.Red))).Transform(dom.Rotate(dom.Deg(10))).Filter(dom.Blur(dom.Px(4))).FontFamily(dom.FontFamilies("Inter")).LineClamp(2).Transition(dom.Transition{Property:dom.PropOpacity}).AnimateSpin()`, ""},
		{"string width", `e.W("320px")`, "cannot use"},
		{"color as width", `e.W(dom.Blue)`, "cannot use"},
		{"length as color", `e.Bg(dom.Px(4))`, "cannot use"},
		{"auto padding", `e.P(dom.Auto())`, "cannot use"},
		{"percentage border", `e.Border(dom.Percent(10))`, "cannot use"},
		{"color as shadow", `e.Shadow(dom.Blue)`, "cannot use"},
		{"color as text size", `e.TextSize(dom.Blue)`, "cannot use"},
		{"string cursor", `e.Cursor("pointer")`, "cannot use"},
		{"string overflow", `e.Overflow("hidden")`, "cannot use"},
		{"font weight as radius", `e.Rounded(dom.WeightBold)`, "cannot use"},
		{"string cast as color", `e.Bg(dom.Color("red"))`, "cannot convert"},
		{"length as angle", `e.Rotate(dom.Px(12))`, "cannot use"},
		{"length cast as color", `e.Bg(dom.Color(dom.Px(12)))`, "cannot convert"},
		{"length cast as angle", `e.Rotate(dom.Angle(dom.Px(12)))`, "cannot convert"},
		{"angle cast as image", `e.BgImage(dom.ImageValue(dom.Deg(12)))`, "cannot convert"},
		{"color as filter", `e.Filter(dom.Blue)`, "cannot use"},
		{"string background image", `e.BgImage("url(x)")`, "cannot use"},
		{"string font family", `e.FontFamily("Inter")`, "cannot use"},
		{"string transition property", `e.Transition(dom.Transition{Property:"opacity"})`, "cannot use"},
		{"string media query", `e.Media("(min-width: 600px)",func(s dom.Style) dom.Style{return s.P4()})`, "cannot use"},
		{"wrong conditional return", `e.Hover(func(s dom.Style) dom.Color{return dom.Blue})`, "cannot use"},
	}
	temporary := t.TempDir()
	for _, test := range cases {
		t.Run(test.name, func(t *testing.T) {
			source := "package main\nimport dom \"github.com/23jdd/dom\"\nfunc main() { var e dom.Element; " + test.expression + " }\n"
			path := filepath.Join(temporary, "main.go")
			if err := os.WriteFile(path, []byte(source), 0600); err != nil {
				t.Fatal(err)
			}
			cmd := exec.Command("go", "build", "-buildvcs=false", "-o", filepath.Join(temporary, "check.wasm"), path)
			for _, env := range os.Environ() {
				key := strings.ToUpper(strings.SplitN(env, "=", 2)[0])
				if key != "GOOS" && key != "GOARCH" {
					cmd.Env = append(cmd.Env, env)
				}
			}
			cmd.Env = append(cmd.Env, "GOOS=js", "GOARCH=wasm")
			output, err := cmd.CombinedOutput()
			if test.diagnostic == "" {
				if err != nil {
					t.Fatalf("valid API did not compile: %s", output)
				}
			} else if err == nil || !strings.Contains(string(output), test.diagnostic) {
				t.Fatalf("expected compiler diagnostic %q; err=%v\n%s", test.diagnostic, err, output)
			}
		})
	}
}
