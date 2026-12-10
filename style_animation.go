package dom

import (
	"crypto/sha256"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Easing struct{ css string }

func (v Easing) String() string {
	if v.css == "" {
		return "ease"
	}
	return v.css
}

var (
	EaseLinear = Easing{"linear"}
	EaseIn     = Easing{"ease-in"}
	EaseOut    = Easing{"ease-out"}
	EaseInOut  = Easing{"ease-in-out"}
)

func CubicBezier(x1, y1, x2, y2 float64) Easing {
	if x1 < 0 || x1 > 1 || x2 < 0 || x2 > 1 {
		panic("dom: cubic-bezier x coordinates must be in [0,1]")
	}
	return Easing{"cubic-bezier(" + number(x1) + ", " + number(y1) + ", " + number(x2) + ", " + number(y2) + ")"}
}
func Steps(count int, atStart bool) Easing {
	if count < 1 {
		panic("dom: steps must be positive")
	}
	position := "end"
	if atStart {
		position = "start"
	}
	return Easing{fmt.Sprintf("steps(%d, %s)", count, position)}
}

type Property struct{ name string }

var (
	PropAll             = Property{"all"}
	PropOpacity         = Property{"opacity"}
	PropTransform       = Property{"transform"}
	PropTranslate       = Property{"translate"}
	PropScale           = Property{"scale"}
	PropRotate          = Property{"rotate"}
	PropColor           = Property{"color"}
	PropBackgroundColor = Property{"background-color"}
	PropShadow          = Property{"box-shadow"}
	PropWidth           = Property{"width"}
	PropHeight          = Property{"height"}
	PropFilter          = Property{"filter"}
	PropBorderColor     = Property{"border-color"}
)

type Transition struct {
	Property        Property
	Duration, Delay time.Duration
	Timing          Easing
}

func seconds(value time.Duration) string { return number(float64(value)/float64(time.Second)) + "s" }
func (v Transition) String() string {
	if v.Property.name == "" || v.Duration < 0 {
		panic("dom: transition needs a property and nonnegative duration")
	}
	return v.Property.name + " " + seconds(v.Duration) + " " + v.Timing.String() + " " + seconds(v.Delay)
}
func (s Style) Transition(values ...Transition) Style {
	if len(values) == 0 {
		return s.css("transition", "none")
	}
	parts := make([]string, len(values))
	for i, v := range values {
		parts[i] = v.String()
	}
	return s.css("transition", strings.Join(parts, ", "))
}
func (s Style) TransitionAll() Style { return s.css("transition-property", "all") }
func (s Style) TransitionColors() Style {
	return s.css("transition-property", "color, background-color, border-color, text-decoration-color, fill, stroke")
}
func (s Style) TransitionTransform() Style {
	return s.css("transition-property", "transform, translate, scale, rotate")
}
func (s Style) TransitionNone() Style { return s.css("transition-property", "none") }
func (s Style) Duration(value time.Duration) Style {
	if value < 0 {
		panic("dom: negative duration")
	}
	return s.css("transition-duration", seconds(value))
}
func (s Style) Delay(value time.Duration) Style { return s.css("transition-delay", seconds(value)) }
func (s Style) Ease(value Easing) Style         { return s.css("transition-timing-function", value.String()) }

type Keyframe struct {
	At    Percentage
	Style Style
}
type Keyframes struct{ name, css string }

func NewKeyframes(frames ...Keyframe) Keyframes {
	if len(frames) < 2 {
		panic("dom: at least two keyframes are required")
	}
	frames = append([]Keyframe(nil), frames...)
	sort.SliceStable(frames, func(i, j int) bool { return frames[i].At.value < frames[j].At.value })
	var body strings.Builder
	for _, frame := range frames {
		if frame.At.value < 0 || frame.At.value > 100 || len(frame.Style.rules) > 0 || len(frame.Style.animations) > 0 {
			panic("dom: invalid keyframe")
		}
		body.WriteString(frame.At.String() + "{" + frame.Style.declarationsCSS() + "}")
	}
	digest := sha256.Sum256([]byte(body.String()))
	name := fmt.Sprintf("dom-kf-%x", digest[:8])
	return Keyframes{name, "@keyframes " + name + "{" + body.String() + "}"}
}

type IterationCount struct{ css string }

func Iterations(count float64) IterationCount {
	if count < 0 {
		panic("dom: negative iteration count")
	}
	return IterationCount{number(count)}
}

var Forever = IterationCount{"infinite"}

type AnimationDirection uint8

const (
	AnimationNormal AnimationDirection = iota
	AnimationReverse
	AnimationAlternate
	AnimationAlternateReverse
)

func (v AnimationDirection) String() string {
	values := [...]string{"normal", "reverse", "alternate", "alternate-reverse"}
	if int(v) >= len(values) {
		panic("dom: invalid animation direction")
	}
	return values[v]
}

type AnimationFill uint8

const (
	FillNone AnimationFill = iota
	FillForwards
	FillBackwards
	FillBoth
)

func (v AnimationFill) String() string {
	values := [...]string{"none", "forwards", "backwards", "both"}
	if int(v) >= len(values) {
		panic("dom: invalid animation fill")
	}
	return values[v]
}

type Animation struct {
	Frames          Keyframes
	Duration, Delay time.Duration
	Timing          Easing
	Repeat          IterationCount
	Direction       AnimationDirection
	Fill            AnimationFill
	Paused          bool
}

func (v Animation) String() string {
	if v.Frames.name == "" || v.Duration < 0 {
		panic("dom: animation requires keyframes and nonnegative duration")
	}
	repeat := v.Repeat.css
	if repeat == "" {
		repeat = "1"
	}
	state := "running"
	if v.Paused {
		state = "paused"
	}
	return v.Frames.name + " " + seconds(v.Duration) + " " + v.Timing.String() + " " + seconds(v.Delay) + " " + repeat + " " + v.Direction.String() + " " + v.Fill.String() + " " + state
}
func (s Style) Animate(values ...Animation) Style {
	if len(values) == 0 {
		return s.AnimateNone()
	}
	parts := make([]string, len(values))
	definitions := append([]Keyframes(nil), s.animations...)
	for i, v := range values {
		parts[i] = v.String()
		definitions = append(definitions, v.Frames)
	}
	s.animations = definitions
	return s.css("animation", strings.Join(parts, ", "))
}
func (s Style) AnimateNone() Style    { return s.css("animation", "none") }
func (s Style) AnimatePaused() Style  { return s.css("animation-play-state", "paused") }
func (s Style) AnimateRunning() Style { return s.css("animation-play-state", "running") }
func (s Style) AnimateSpin() Style {
	return s.Animate(Animation{Frames: NewKeyframes(Keyframe{Percent(0), Styles().Rotate(Deg(0))}, Keyframe{Percent(100), Styles().Rotate(Deg(360))}), Duration: time.Second, Timing: EaseLinear, Repeat: Forever})
}
func (s Style) AnimatePulse() Style {
	return s.Animate(Animation{Frames: NewKeyframes(Keyframe{Percent(0), Styles().Opacity(1)}, Keyframe{Percent(50), Styles().Opacity(.5)}, Keyframe{Percent(100), Styles().Opacity(1)}), Duration: 2 * time.Second, Timing: EaseInOut, Repeat: Forever})
}
func (s Style) AnimateBounce() Style {
	return s.Animate(Animation{Frames: NewKeyframes(Keyframe{Percent(0), Styles().TranslateY(Percent(-25))}, Keyframe{Percent(50), Styles().TranslateY(Px(0))}, Keyframe{Percent(100), Styles().TranslateY(Percent(-25))}), Duration: time.Second, Repeat: Forever})
}
