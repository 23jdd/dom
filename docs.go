// Package dom provides chainable, imperative DOM operations for Go WebAssembly.
// Build with GOOS=js GOARCH=wasm. Elements wrap live DOM nodes; no virtual DOM or
// renderer is involved. Call Remove or Dispose to release managed event handlers.
package dom
