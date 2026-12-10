//go:build js && wasm

package dom

import (
	"fmt"
	"net/url"
	"sort"
	"strings"
	"syscall/js"
)

// Location is a snapshot, not a mutable reference to window.location.
type Location struct{ Href, Pathname, Search, Hash string }

func (l Location) Query() url.Values {
	values, _ := url.ParseQuery(strings.TrimPrefix(l.Search, "?"))
	return values
}

// LocationSource exposes explicit reactive subscriptions without a signal runtime.
type LocationSource struct{}

func UseLocation() LocationSource { return LocationSource{} }
func (LocationSource) Get() Location {
	l := js.Global().Get("location")
	return Location{Href: l.Get("href").String(), Pathname: l.Get("pathname").String(), Search: l.Get("search").String(), Hash: l.Get("hash").String()}
}

var locationObservers = make(map[uint64]func(Location))
var nextObserverID uint64
var stopHistoryEvents CancelFunc
var locationQueue []Location
var notifyingLocation bool

// Subscribe immediately calls fn, then observes Navigate, popstate and hashchange.
// Call the returned function when the subscriber is no longer needed.
func (source LocationSource) Subscribe(fn func(Location)) CancelFunc {
	if fn == nil {
		panic("dom: nil location subscriber")
	}
	if len(locationObservers) == 0 {
		window := js.Global().Get("window")
		pop := listen(window, "popstate", func(Event) { notifyLocation() })
		hash := listen(window, "hashchange", func(Event) { notifyLocation() })
		stopHistoryEvents = func() { pop(); hash() }
	}
	nextObserverID++
	id := nextObserverID
	locationObservers[id] = fn
	fn(source.Get())
	return func() {
		if _, ok := locationObservers[id]; !ok {
			return
		}
		delete(locationObservers, id)
		if len(locationObservers) == 0 && stopHistoryEvents != nil {
			stopHistoryEvents()
			stopHistoryEvents = nil
		}
	}
}

func notifyLocation() {
	locationQueue = append(locationQueue, UseLocation().Get())
	if notifyingLocation {
		return
	}
	notifyingLocation = true
	defer func() { notifyingLocation = false; locationQueue = nil }()
	for len(locationQueue) > 0 {
		location := locationQueue[0]
		locationQueue = locationQueue[1:]
		ids := make([]uint64, 0, len(locationObservers))
		for id := range locationObservers {
			ids = append(ids, id)
		}
		sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
		for _, id := range ids {
			if fn, ok := locationObservers[id]; ok {
				fn(location)
			}
		}
	}
}

type NavigateOptions struct {
	Replace bool
	State   any
}

// Navigate updates same-origin history and notifies location subscribers.
// It does not reload the document. Direct history.pushState calls are not observed.
func Navigate(path string, options ...NavigateOptions) error {
	if len(options) > 1 {
		return fmt.Errorf("dom: expected at most one NavigateOptions")
	}
	var opt NavigateOptions
	if len(options) == 1 {
		opt = options[0]
	}
	target, err := navigationURL(path)
	if err != nil {
		return err
	}
	method := "pushState"
	if opt.Replace {
		method = "replaceState"
	}
	if err := changeHistory(method, opt.State, target); err != nil {
		return err
	}
	notifyLocation()
	return nil
}
func navigationURL(path string) (href string, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("dom: invalid navigation URL: %v", recovered)
		}
	}()
	location := js.Global().Get("location")
	target := js.Global().Get("URL").New(path, location.Get("href"))
	if target.Get("origin").String() != location.Get("origin").String() || target.Get("username").String() != "" || target.Get("password").String() != "" {
		return "", fmt.Errorf("dom: Navigate requires a same-origin URL")
	}
	return target.Get("href").String(), nil
}
func changeHistory(method string, state any, href string) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("dom: history update failed: %v", recovered)
		}
	}()
	js.Global().Get("history").Call(method, state, "", href)
	return nil
}

// MatchRoute supports exact paths, :named segments, and a final *wildcard.
// Parameters are percent-decoded once; query strings are not route segments.
func MatchRoute(pattern, pathname string) (map[string]string, bool) {
	parts := routeParts(pattern)
	path := routeParts(pathname)
	params := make(map[string]string)
	for i, part := range parts {
		if strings.HasPrefix(part, "*") {
			if i != len(parts)-1 || len(part) == 1 || i > len(path) {
				return nil, false
			}
			value, err := url.PathUnescape(strings.Join(path[i:], "/"))
			if err != nil {
				return nil, false
			}
			params[part[1:]] = value
			return params, true
		}
		if i >= len(path) {
			return nil, false
		}
		value, err := url.PathUnescape(path[i])
		if err != nil {
			return nil, false
		}
		if strings.HasPrefix(part, ":") {
			if len(part) == 1 || value == "" {
				return nil, false
			}
			params[part[1:]] = value
		} else {
			literal, err := url.PathUnescape(part)
			if err != nil || literal != value {
				return nil, false
			}
		}
	}
	if len(parts) != len(path) {
		return nil, false
	}
	return params, true
}
func routeParts(path string) []string {
	path = strings.Trim(path, "/")
	if path == "" {
		return nil
	}
	return strings.Split(path, "/")
}

// Route declarations are matched in order. Put specific routes before wildcards.
type Route struct {
	Path string
	View func() Element
}

var activeRoutePattern string
var stopMountedRoutes CancelFunc

// UseParams uses the active mounted route, or an explicitly supplied pattern.
// Each call reads the current URL and returns an independent parameter map.
func UseParams(pattern ...string) map[string]string {
	if len(pattern) > 1 {
		panic("dom: expected at most one route pattern")
	}
	p := activeRoutePattern
	if len(pattern) == 1 {
		p = pattern[0]
	}
	if p == "" {
		return map[string]string{}
	}
	params, ok := MatchRoute(p, UseLocation().Get().Pathname)
	if !ok {
		return map[string]string{}
	}
	return params
}

// MountRoutes mounts the application's route outlet. Mounting another replaces
// the previous outlet. The returned cancellation function also clears the view.
// Removing/disposing the outlet automatically cancels its subscription.
func MountRoutes(host Element, routes ...Route) CancelFunc {
	for _, route := range routes {
		if route.View == nil {
			panic("dom: nil route view")
		}
	}
	if stopMountedRoutes != nil {
		stopMountedRoutes()
	}
	var stopSubscription CancelFunc
	var unown CancelFunc
	active := true
	stop := func() {
		if !active {
			return
		}
		active = false
		if stopSubscription != nil {
			stopSubscription()
		}
		if unown != nil {
			unown()
		}
		activeRoutePattern = ""
		stopMountedRoutes = nil
		host.Clear()
	}
	stopMountedRoutes = stop
	unown = ownCleanup(host.value, stop)
	stopSubscription = UseLocation().Subscribe(func(location Location) {
		if !active {
			return
		}
		activeRoutePattern = ""
		for _, route := range routes {
			if _, ok := MatchRoute(route.Path, location.Pathname); ok {
				activeRoutePattern = route.Path
				host.ReplaceChildren(route.View())
				return
			}
		}
		host.Clear()
	})
	// The initial synchronous view may dispose the outlet.
	if !active {
		stopSubscription()
	}
	return stop
}
