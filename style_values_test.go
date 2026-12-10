package dom

import (
	"math"
	"testing"
)

func TestTypedCSSValues(t *testing.T) {
	values := []struct {
		value interface{ String() string }
		want  string
	}{
		{Px(320), "320px"}, {Rem(1.5), "1.5rem"}, {Ems(.875), "0.875em"},
		{Vw(100), "100vw"}, {Vh(100), "100vh"}, {Percent(50), "50%"}, {Relative(.5), "50%"},
		{Auto(), "auto"}, {Length{}, "0px"}, {Color{}, "transparent"},
		{RGB(0x2563eb), "#2563eb"}, {RGBA(0x11223380), "#11223380"},
	}
	for _, test := range values {
		if got := test.value.String(); got != test.want {
			t.Errorf("got %q, want %q", got, test.want)
		}
	}
	shadow := BoxShadow{OffsetY: Px(4), Blur: Px(12), Spread: Px(-2), Color: RGBA(0x00000014), Inset: true}
	if got := shadow.String(); got != "inset 0px 4px 12px -2px #00000014" {
		t.Fatalf("invalid shadow serialization: %s", got)
	}
}

func TestHexValidation(t *testing.T) {
	for _, input := range []string{"#fff", "#ABCD", "#2563eb", "#00000080"} {
		if _, err := Hex(input); err != nil {
			t.Errorf("valid color %q: %v", input, err)
		}
	}
	for _, input := range []string{"red", "#12", "#ggg", "#ffffff;display:none", "#-12", "# fff"} {
		if _, err := Hex(input); err == nil {
			t.Errorf("invalid color accepted: %q", input)
		}
	}
}

func TestInvalidStyleValues(t *testing.T) {
	cases := map[string]func(){
		"NaN":                  func() { Px(math.NaN()) },
		"infinity":             func() { Percent(math.Inf(1)) },
		"overflowing RGB":      func() { RGB(0x1000000) },
		"negative shadow blur": func() { _ = BoxShadow{Blur: Px(-1)}.String() },
		"invalid cursor":       func() { _ = CursorKind(255).String() },
		"invalid overflow":     func() { _ = OverflowMode(255).String() },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid CSS value must be rejected")
				}
			}()
			fn()
		})
	}
}
