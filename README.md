# Go WASM DOM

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