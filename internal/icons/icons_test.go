package icons

import "testing"

func TestEveryIconParses(t *testing.T) {
	once.Do(load)
	if len(svgs) != len(bodies) {
		t.Fatalf("parsed %d of %d icons", len(svgs), len(bodies))
	}
	for name := range bodies {
		if svgs[name] == nil {
			t.Fatalf("icon %q did not parse", name)
		}
	}
}

func TestDefaultAndAliases(t *testing.T) {
	if !Has(Default()) {
		t.Fatalf("default icon %q is missing", Default())
	}
	found := Search("regenerate")
	if len(found) == 0 || found[0] != "renew" {
		t.Fatalf("alias search failed: %v", found)
	}
	if got := Search("zzzz"); len(got) != 0 {
		t.Fatalf("unexpected matches: %v", got)
	}
}
