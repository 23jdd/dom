//go:build js && wasm

package dom

import "syscall/js"

type cleanup struct {
	target js.Value
	fn     func()
}

var cleanups = make(map[uint64]cleanup)
var nextCleanupID uint64

func ownCleanup(target js.Value, fn func()) CancelFunc {
	nextCleanupID++
	id := nextCleanupID
	cleanups[id] = cleanup{target: target, fn: fn}
	return func() { delete(cleanups, id) }
}
func within(root, target js.Value) bool {
	return root.Equal(target) || (target.Get("nodeType").Type() == js.TypeNumber && root.Call("contains", target).Bool())
}
