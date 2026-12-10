# Go WASM DOM
[中文](./README.md)

A lightweight, declarative and chainable DOM manipulation library for Go WebAssembly, inspired by Tailwind CSS and modern UI development patterns.

## Overview

Go WASM DOM provides an expressive Go API for building and manipulating browser interfaces without writing JavaScript or manually dealing with low-level DOM operations.

Inspired by Tailwind CSS's utility-first philosophy, it provides composable styling utilities, responsive layout helpers, and a fluent API for constructing DOM elements.

Instead of writing verbose DOM manipulation code, developers can build interfaces using small, reusable, chainable operations.

## Core Philosophy

- **Utility-First Styling** — Compose interfaces using small styling utilities, inspired by Tailwind CSS.
- **Declarative DOM API** — Build DOM structures using expressive and composable Go functions.
- **Chainable Interface** — Configure elements through fluent method chaining.
- **Direct DOM Manipulation** — Update the actual DOM without requiring a Virtual DOM or reconciliation process.
- **Reactive-Friendly** — Provide a foundation for integrating signals, effects, and reactive state.
- **Lifecycle-Aware Events** — Automatically manage event listeners and Go callback resources through cleanup functions.
- **Responsive Design** — Support breakpoint-based styling such as SM, MD, LG, and XL.

## Features

### DOM Manipulation
- Element creation and removal
- Attribute and property management
- DOM tree composition
- Text and HTML content
- Element querying

### Utility-First Styling
- Flexbox and Grid layouts
- Spacing and sizing
- Typography
- Colors and backgrounds
- Borders and shadows
- Positioning
- Responsive breakpoints
- Hover, focus, and active states

### Event System
- Click, input, change, submit
- Keyboard and mouse events
- Event propagation control
- Event listener removal
- Automatic `js.Func` lifecycle management

### WebAssembly Integration
- Native Go API
- Direct browser DOM access

- Browser API integration

## Design Goal

Make browser DOM development feel as natural as writing ordinary Go code, while retaining the flexibility and expressiveness of modern utility-first CSS frameworks.

## Typed style API

The chainable API follows [NSH's Rust style methods](https://nsh.dev/modules/style-reference/), with Go names and typed values. Both DOM elements and reusable `Style` values expose the same style methods.

```go
card := dom.Styles().P6().RoundedXL().ShadowMD().Bg(dom.White)

dom.Div().Apply(card).Grid().GridCols(1).
    MD(func(s dom.Style) dom.Style { return s.GridCols(3) }).
    Hover(func(s dom.Style) dom.Style { return s.Bg(dom.RGB(0xeff6ff)) }).
    ContainerMin(dom.Px(480), func(s dom.Style) dom.Style { return s.Gap6() })
```

| Category | Typed support |
| --- | --- |
| Layout | Flex, alignment, wrapping, Grid tracks / minmax / fr / repeat / auto-fit, span and placement |
| Size and spacing | Dimensions, percentages, auto where allowed, standard utility scale, logical sides, calc / min / max / clamp |
| States | Hover, FocusStyle, FocusVisible, FocusWithin, Active, DisabledStyle, CheckedStyle, validation, sibling / child states, Group and Peer |
| Responsive | SM / MD / LG / XL / XXL, typed viewport queries, dark scheme, reduced motion, orientation, print, named and unnamed container size queries |
| Typography | Font stacks, weight, size, line height, letter and word spacing, wrapping, word breaking, decoration, multiline clamp, text shadows, caret and accent colors |
| Paint | RGB / RGBA / HSL / HSLA, colors, linear / radial / conic gradients, background images and layers, blending, borders / outline / corners / shadows |
| Effects | Typed transform operations and angles, individual translate / rotate / scale, perspective, filters, backdrop filters |
| Masks | Typed image and gradient masks, mask mode / composite, circle / inset / polygon clip paths |
| Motion | Typed transitions, duration / delay / easing, cubic-bezier / steps, keyframes, animation iterations / direction / fill / pause; spin / pulse / bounce presets |
| Interaction | Cursor, visibility, pointer events, selection, object fit, overflow, resize, scrolling, touch action |

### Units and type checking

```go
dom.Div().W(dom.Px(320)).H(dom.Auto()).P(dom.Rem(1)).
    TextColor(dom.RGB(0x2563eb)).Rotate(dom.Deg(12)).
    Filter(dom.Blur(dom.Px(4)), dom.Saturate(1.1))
```

`Length`, `Percentage`, `Dimension`, `DefiniteLength`, `Color`, `Angle`, `ImageValue`, `TransformOp`, `FilterOp`, `GridTrack`, and motion values are distinct types. A color cannot be passed as a length, `Auto()` cannot be used as padding, and CSS strings cannot be used as typed images, angles, filters, or media queries. Values with numeric constraints are checked at runtime; the browser resolves computed lengths and CSS variables.

`P4()` / `Gap4()` / `W4()` follow the web spacing scale (`4 = 1rem`); custom `P(dom.Px(16))` is exactly `16px`. Named corner sizes follow NSH's pixel values (`RoundedXL() = 12px`). Numeric utilities include half steps such as `P0p5()`.

### State and responsive composition

```go
dom.Button().Bg(dom.Blue).TextColor(dom.White).
    Hover(func(s dom.Style) dom.Style { return s.Bg(dom.RGB(0x1d4ed8)) }).
    FocusVisible(func(s dom.Style) dom.Style {
        return s.Outline(dom.Px(2)).OutlineColor(dom.Blue).OutlineOffset(dom.Px(2))
    }).
    DisabledStyle(func(s dom.Style) dom.Style { return s.Opacity(.4) }).
    MD(func(s dom.Style) dom.Style {
        return s.P6().Hover(func(s dom.Style) dom.Style { return s.ShadowLG() })
    })
```

`Focus()` still moves keyboard focus; `FocusStyle(...)` defines `:focus`. `Disabled(bool)` changes the DOM property; `DisabledStyle(...)` defines `:disabled`. Use `Group()` on an ancestor for `GroupHover(...)`, and `Peer()` on a preceding sibling for `PeerChecked(...)` / `PeerDisabled(...)`.

Breakpoints are 640 / 768 / 1024 / 1280 / 1536 CSS pixels. `Media(dom.MediaAnd(dom.ViewportMin(dom.Px(600)), dom.Landscape), callback)` supports custom combinations. Container queries operate on descendants of an element with `ContainerInlineSize()` or `ContainerSize()`, not on that container itself. `ContainerQuery(name, width, minimum, callback)` targets a named container; `ContainerName(name)` sets its name.

### Animation

```go
// import "time"
fade := dom.NewKeyframes(
    dom.Keyframe{At: dom.Percent(0), Style: dom.Styles().Opacity(0)},
    dom.Keyframe{At: dom.Percent(100), Style: dom.Styles().Opacity(1)},
)
dom.Div().Animate(dom.Animation{
    Frames: fade, Duration: 250 * time.Millisecond, Timing: dom.EaseOut, Fill: dom.FillBoth,
}).MotionReduce(func(s dom.Style) dom.Style { return s.AnimateNone() })
```

`Transition(dom.Transition{Property: dom.PropOpacity, Duration: 200 * time.Millisecond})` accepts typed properties. `TransitionAll().Duration(...).Ease(...)` is the short form. Multiple transitions and animations are supported. Keyframe names derive from their contents and definitions are deduplicated within an element's sheet. Keyframes accept declarations, not nested state or media rules.

### Cascade and lifecycle

`Style` values are immutable: deriving one does not change its source. `Apply(style)` merges; `SetStyle(style)` replaces managed declarations, conditions and keyframes. Styles use a per-node attribute selector in managed stylesheets, so pseudo-classes and media queries can override base declarations through the native cascade. Among equally specific conditional rules, declaration order applies. External stylesheets participate in the normal CSS cascade; explicit inline styles take precedence.

`GetCSS(property)` reads the managed base declaration or an explicit inline declaration. Use the browser's `getComputedStyle` through `JSValue()` to inspect the active computed value. `RemoveCSS(property)` removes that base property; `ClearStyles()` removes all managed CSS while retaining events. `Remove()` and `Dispose()` clean managed styles and keyframes as well as listeners; `Detach()` retains them for reuse. Call `Dispose()` for discarded, unmounted styled nodes. DOM removal through raw JavaScript requires explicit cleanup.

`Class`, `style.From`, `style.FromString`, and `UnsafeCSS` are explicit CSS interoperability paths; CSS text supplied there is outside Go's type checking. The HTML style-element constructor is now `StyleTag()` to leave the `Style` name available for typed reusable styles.

### Run and verify

```powershell
node scripts/serve.mjs          # typed style showcase at http://127.0.0.1:8080
go test ./...                  # serialization, composition, validation and real compiler rejection tests
node scripts/test-browser.mjs  # Go WASM tests in Chromium / Chrome / Edge
go generate ./...              # regenerate numeric utilities, enums and Element forwarding methods
```

The browser must support the CSS features used (notably container queries, masking, backdrop filters and individual transform properties). This implements the categories above; it does not claim every CSS grammar, every Tailwind utility, or NSH's native rendering and reactive runtime.
