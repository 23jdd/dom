package dom

import (
	"strings"
	"testing"
	"time"
)

func TestStyleCompositionAndConditions(t *testing.T) {
	base := Styles().P4().Bg(White)
	left := base.Bg(Blue).Hover(func(s Style) Style { return s.Bg(Black).Scale(1.1) }).MD(func(s Style) Style {
		return s.Grid().GridCols(3).FocusStyle(func(s Style) Style { return s.Outline(Px(2)) })
	}).ContainerMin(Px(400), func(s Style) Style { return s.Gap6() })
	right := base.Bg(Red)
	if strings.Contains(base.render(".base"), Blue.String()) || strings.Contains(right.render(".right"), "hover") {
		t.Fatal("derived styles mutated shared base")
	}
	css := left.render(".card")
	for _, want := range []string{".card{padding:1rem;background-color:#3b82f6;}", ".card:hover{background-color:#000000;scale:1.1;}", "@media (min-width: 768px){.card{display:grid;grid-template-columns:repeat(3, minmax(0, 1fr));}", ".card:focus{outline-width:2px;outline-style:solid;}", "@container (min-width: 400px){.card{gap:1.5rem;}}"} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in %s", want, css)
		}
	}
	if strings.Count(css, "background-color:#ffffff") != 0 {
		t.Fatal("overwritten base declarations retained")
	}
	merged := base.Apply(Styles().Pl(Px(8))).P6()
	if merged.declarationsCSS() != "background-color:#ffffff;padding-left:8px;padding:1.5rem;" {
		t.Fatal("shorthand ordering changed", merged.declarationsCSS())
	}
	if Styles().P4().StyleWhen(false, func(s Style) Style { return s.P6() }).declarationsCSS() != "padding:1rem;" {
		t.Fatal("false StyleWhen modified style")
	}
}

func TestTypedEffectsAndTypography(t *testing.T) {
	style := Styles().BgImage(LinearGradient(Deg(135), Stop(Blue), StopAt(Red, Percent(100)))).
		MaskImage(RadialGradient(Stop(White), Stop(Transparent))).
		Transform(TranslateX(Px(4)), Rotate(Deg(30)), Scale2D(1.1, 1.1)).
		Filter(Blur(Px(4)), Brightness(1.2)).BackdropFilter(Saturate(1.1)).
		FontFamily(FontFamilies("Inter", "A\"B")).LeadingRelaxed().TrackingWide().LineClamp(3).
		TextShadow(TextShadow{OffsetY: Px(1), Blur: Px(2), Color: Black})
	css := style.declarationsCSS()
	for _, want := range []string{"linear-gradient(135deg, #3b82f6, #ef4444 100%)", "mask-image:radial-gradient(circle, #ffffff, #00000000)", "transform:translateX(4px) rotate(30deg) scale(1.1, 1.1)", "filter:blur(4px) brightness(1.2)", "font-family:\"Inter\", \"A\\\"B\"", "line-height:1.625", "letter-spacing:0.025em", "-webkit-line-clamp:3"} {
		if !strings.Contains(css, want) {
			t.Errorf("missing %q in %s", want, css)
		}
	}
	if got := URLImage("a\");color:red;/*").String(); got != "url(\"a\\\");color:red;/*\")" {
		t.Fatalf("URL escaping failed: %q", got)
	}
	if got := cssString("line\nend"); got != "\"line\\a end\"" {
		t.Fatalf("CSS control escaping failed: %q", got)
	}
	if got := CalcSub(Percent(100), Px(24)).String(); got != "calc(100% - 24px)" {
		t.Fatal(got)
	}
	if got := Styles().GridTemplateColumns(FixedTrack(Px(200)), MinMax(FixedTrack(Px(0)), Fr(1))).declarationsCSS(); got != "grid-template-columns:200px minmax(0px, 1fr);" {
		t.Fatal(got)
	}
}

func TestTypedAnimationDefinitions(t *testing.T) {
	frames := NewKeyframes(Keyframe{Percent(100), Styles().Opacity(1)}, Keyframe{Percent(0), Styles().Opacity(0)})
	same := NewKeyframes(Keyframe{Percent(0), Styles().Opacity(0)}, Keyframe{Percent(100), Styles().Opacity(1)})
	if frames.name != same.name {
		t.Fatal("keyframe names are not deterministic")
	}
	css := Styles().Animate(Animation{Frames: frames, Duration: 200 * time.Millisecond, Delay: -50 * time.Millisecond, Timing: EaseOut, Repeat: Forever, Fill: FillBoth}).
		Hover(func(s Style) Style { return s.Animate(Animation{Frames: frames, Duration: time.Second}) }).render(".item")
	if strings.Count(css, "@keyframes ") != 1 || !strings.Contains(css, "0%{opacity:0;}100%{opacity:1;}") || !strings.Contains(css, "0.2s ease-out -0.05s infinite normal both running") {
		t.Fatal("invalid animation output", css)
	}
	transition := Styles().Transition(Transition{Property: PropOpacity, Duration: 200 * time.Millisecond, Timing: CubicBezier(.4, 0, .2, 1)}).declarationsCSS()
	if !strings.Contains(transition, "transition:opacity 0.2s cubic-bezier(0.4, 0, 0.2, 1) 0s;") {
		t.Fatal(transition)
	}
}

func TestAdvancedStyleValidation(t *testing.T) {
	cases := map[string]func(){
		"one gradient stop": func() { _ = LinearGradient(Deg(0), Stop(White)) },
		"invalid bezier":    func() { _ = CubicBezier(-1, 0, 1, 1) },
		"negative duration": func() { _ = Styles().Duration(-time.Second) },
		"keyframe condition": func() {
			_ = NewKeyframes(Keyframe{Percent(0), Styles().Hover(func(s Style) Style { return s.P4() })}, Keyframe{Percent(100), Styles()})
		},
		"out of range keyframe":          func() { _ = NewKeyframes(Keyframe{Percent(-1), Styles()}, Keyframe{Percent(100), Styles()}) },
		"container identifier injection": func() { _ = Styles().ContainerName("x){body{color:red}") },
		"flexible minimum":               func() { _ = MinMax(Fr(1), Fr(2)) },
		"negative padding":               func() { _ = Styles().P(Px(-1)) },
		"invalid enum":                   func() { _ = Styles().ObjectFit(ObjectFitMode(255)) },
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if recover() == nil {
					t.Error("invalid style value accepted")
				}
			}()
			fn()
		})
	}
}
