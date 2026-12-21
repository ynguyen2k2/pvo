package history

import "slices"

// EqualComponents compares trusted live components with another snapshot or
// components loaded from JSONB. Keys are unique and origins are sorted by the
// codecs and storage reader. Component order and JSON key order are immaterial.
func EqualComponents(live, other []Component) bool {
	if len(live) != len(other) {
		return false
	}
	byKey := make(map[string]Component, len(live))
	for _, c := range live {
		byKey[c.Key] = c
	}
	if len(byKey) != len(live) {
		return false
	}
	for _, c := range other {
		want, ok := byKey[c.Key]
		if !ok || c.Kind != want.Kind || !slices.Equal(c.Origins, want.Origins) || !exactPayload(c.Value, want.Value) {
			return false
		}
		delete(byKey, c.Key)
	}
	return true
}
