package eval

import "testing"

func TestAllGatesPass(t *testing.T) {
	for _, g := range Run() {
		if !g.Pass {
			t.Errorf("gate %s failed: %s", g.Name, g.Detail)
		}
	}
}
