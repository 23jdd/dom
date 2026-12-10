# WASM DOM
[English](./README-En.md)

用于 Go WebAssembly 的轻量级、声明性和可链接的 DOM 操作库，受到 Tailwind CSS 和现代 UI 开发模式的启发。

## 概述

Go WASM DOM 提供了一个富有表现力的 Go API，用于构建和操作浏览器界面，而无需编写 JavaScript 或手动处理低级 DOM 操作。

受到 Tailwind CSS 实用程序优先理念的启发，它提供了可组合的样式实用程序、响应式布局帮助程序以及用于构建 DOM 元素的流畅 API。

开发人员可以使用小型、可重用、可链接的操作来构建界面，而不是编写冗长的 DOM 操作代码。

## 核心理念

- **实用程序优先样式** — 受 Tailwind CSS 启发，使用小型样式实用程序构建界面。
- **声明性 DOM API** — 使用富有表现力和可组合的 Go 函数构建 DOM 结构。
- **可链接接口** — 通过流畅的方法链接配置元素。
- **直接 DOM 操作** — 更新实际 DOM，无需虚拟 DOM 或协调过程。
- **反应友好** — 为集成信号、效果和反应状态提供基础。
- **生命周期感知事件** — 通过清理函数自动管理事件侦听器和 Go 回调资源。
- **响应式设计** — 支持基于断点的样式，例如 SM、MD、LG 和 XL。

## 特点

### DOM 操作
- 元素的创建和删除
- 属性和财产管理
- DOM树组成
- 文本和 HTML 内容
- 元素查询

### 实用至上的造型
- Flexbox 和网格布局
- 间距和尺寸
- 版式
- 颜色和背景
- 边框和阴影
- 定位
- 响应断点
- 悬停、焦点和活动状态

### 事件系统
- 点击、输入、更改、提交
- 键盘和鼠标事件
- 事件传播控制
- 事件侦听器删除
- 自动`js.Func`生命周期管理

### WebAssembly 集成
- 原生Go API
- 直接浏览器DOM访问

- 浏览器API集成

## 设计目标

让浏览器 DOM 开发就像编写普通 Go 代码一样自然，同时保留现代实用优先 CSS 框架的灵活性和表现力。

## 类型化风格 API



```go
card := dom.Styles().P6().RoundedXL().ShadowMD().Bg(dom.White)

dom.Div().Apply(card).Grid().GridCols(1).
MD(func(s dom.Style) dom.Style { return s.GridCols(3) }).
Hover(func(s dom.Style) dom.Style { return s.Bg(dom.RGB(0xeff6ff)) }).
ContainerMin(dom.Px(480), func(s dom.Style) dom.Style { return s.Gap6() })
```

|类别 |类型化支持 |
| --- | --- |
|布局|弯曲、对齐、环绕、网格轨道/minmax/fr/重复/自动调整、跨度和放置|
|尺寸和间距|尺寸、百分比、允许时自动、标准实用比例、逻辑边、计算/最小/最大/钳位 |
|州 |悬停、FocusStyle、FocusVisible、FocusWithin、Active、DisabledStyle、CheckedStyle、验证、兄弟/子状态、组和对等 |
|反应灵敏 | SM / MD / LG / XL / XXL、键入视口查询、深色方案、简化运动、方向、打印、命名和未命名容器尺寸查询 |
|版式|字体堆栈、粗细、大小、行高、字母和单词间距、换行、断字、装饰、多行夹、文本阴影、插入符号和强调色 |
|油漆| RGB / RGBA / HSL / HSLA、颜色、线性/径向/圆锥渐变、背景图像和图层、混合、边框/轮廓/角/阴影 |
|效果|类型化变换操作和角度、单独平移/旋转/缩放、透视、滤镜、背景滤镜 |
|口罩|输入图像和渐变蒙版、蒙版模式/复合、圆形/插图/多边形剪辑路径|
|运动|输入过渡、持续时间/延迟/缓动、三次贝塞尔曲线/步长、关键帧、动画迭代/方向/填充/暂停；旋转/脉冲/弹跳预设|
|互动 |光标、可见性、指针事件、选择、对象适合、溢出、调整大小、滚动、触摸操作 |

### 单位和类型检查

```go
dom.Div().W(dom.Px(320)).H(dom.Auto()).P(dom.Rem(1)).
TextColor(dom.RGB(0x2563eb)).Rotate(dom.Deg(12)).
Filter(dom.Blur(dom.Px(4)), dom.Saturate(1.1))
````

`Length`、`Percentage`、`Dimension`、`DefiniteLength`、`Color`、`Angle`、`ImageValue`、`TransformOp`、`FilterOp`、`GridTrack` 和运动值是不同的类型。颜色不能作为长度传递，“Auto()”不能用作填充，CSS 字符串不能用作类型图像、角度、过滤器或媒体查询。在运行时检查具有数字约束的值；浏览器解析计算长度和 CSS 变量。

`P4()` / `Gap4()` / `W4()` 遵循腹板间距比例 (`4 = 1rem`)；自定义 `P(dom.Px(16))` 正好是 `16px`。命名角尺寸遵循 NSH 的像素值 (`RoundedXL() = 12px`)。数字实用程序包括半步，例如“P0p5()”。

### 状态和响应式组合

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
````

`Focus()` 仍然移动键盘焦点； `FocusStyle(...)` 定义 `:focus`。 `Disabled(bool)` 改变 DOM 属性； `DisabledStyle(...)` 定义 `:disabled`。在“GroupHover(...)”的祖先上使用“Group()”，在“PeerChecked(...)”/“PeerDisabled(...)”的前一个兄弟上使用“Peer()”。

断点为 640 / 768 / 1024 / 1280 / 1536 CSS 像素。 `Media(dom.MediaAnd(dom.ViewportMin(dom.Px(600)), dom.Landscape), callback)` 支持自定义组合。容器查询对具有“ContainerInlineSize()”或“ContainerSize()”的元素的后代进行操作，而不是对该容器本身进行操作。 `ContainerQuery（名称，宽度，最小值，回调）` 针对命名容器； `ContainerName(name)` 设置其名称。

### 动画

```go
fade := dom.NewKeyframes(
    dom.Keyframe{At: dom.Percent(0), Style: dom.Styles().Opacity(0)},
    dom.Keyframe{At: dom.Percent(100), Style: dom.Styles().Opacity(1)},
)
dom.Div().Animate(dom.Animation{
    Frames: fade, Duration: 250 * time.Millisecond, Timing: dom.EaseOut, Fill: dom.FillBoth,
}).MotionReduce(func(s dom.Style) dom.Style { return s.AnimateNone() })
```
`Transition(dom.Transition{Property: dom.PropOpacity, Duration: 200 * time.Millisecond})` 接受类型化属性。 `TransitionAll().Duration(...).Ease(...)` 是缩写形式。支持多种过渡和动画。关键帧名称源自其内容，并且定义在元素的工作表中进行了重复数据删除。关键帧接受声明，而不是嵌套状态或媒体规则。

### 级联和生命周期

`Style` 值是不可变的：派生一个值不会改变其来源。 `Apply(style)` 合并； `SetStyle(style)` 替换托管声明、条件和关键帧。样式在托管样式表中使用每个节点的属性选择器，因此伪类和媒体查询可以通过本机级联覆盖基本声明。在同样具体的条件规则中，声明顺序适用。外部样式表参与正常的 CSS 级联；显式内联样式优先。

`GetCSS(property)` 读取托管基声明或显式内联声明。通过“JSValue()”使用浏览器的“getCompulatedStyle”来检查活动的计算值。 `RemoveCSS(property)` 删除该基本属性； `ClearStyles()` 删除所有托管 CSS，同时保留事件。 `Remove()` 和 `Dispose()` 清理托管样式和关键帧以及侦听器； `Detach()` 保留它们以供重用。为丢弃的、未安装的样式节点调用“Dispose()”。通过原始 JavaScript 删除 DOM 需要显式清理。

`Class`、`style.From`、`style.FromString` 和 `UnsafeCSS` 是显式 CSS 互操作路径；那里提供的 CSS 文本不在 Go 的类型检查范围内。 HTML 样式元素构造函数现在是“StyleTag()”，以便为键入的可重用样式保留“Style”名称。

### 运行并验证

````powershell
node scripts/serve.mjs # 类型化样式展示位于 http://127.0.0.1:8080
go test ./... # 序列化、组合、验证和真正的编译器拒绝测试
node scripts/test-browser.mjs # 在 Chromium / Chrome / Edge 中进行 WASM 测试
gogenerate ./... # 重新生成数字实用程序、枚举和元素转发方法
````

浏览器必须支持所使用的 CSS 功能（特别是容器查询、屏蔽、背景过滤器和单独的转换属性）。这实现了上述类别；它并不要求每个 CSS 语法、每个 Tailwind 实用程序或 NSH 的本机渲染和反应式运行时。