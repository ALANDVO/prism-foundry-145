package router

// Provider is a single routable backend within a group.
type Provider struct {
	ID         string
	AtCapacity bool
}

// SelectAvailable returns the ID of the first provider in group that is not
// at capacity, preserving the caller-supplied order (priority order).
//
// It returns ok=false when every provider is at capacity or the group is
// empty, so callers can surface a real "all providers at capacity" error
// rather than silently mis-routing.
func SelectAvailable(group []Provider) (string, bool) {
	for _, p := range group {
		if !p.AtCapacity {
			return p.ID, true
		}
	}
	return "", false
}

// defaultProviderGroup is a group of providers used for default routing.
var defaultProviderGroup = []Provider{
	{ID: "codex-a", AtCapacity: true},
	{ID: "codex-b", AtCapacity: false},
	{ID: "custom-relay", AtCapacity: false},
}

// SelectDefaultProvider returns the first available provider from the
// default group, or ("", false) if all are at capacity.
//
// This demonstrates the capacity fall-through behavior described in
// issue #1418: when codex-a is at capacity, codex-b is selected instead.
func SelectDefaultProvider() (string, bool) {
	return SelectAvailable(defaultProviderGroup)
}
