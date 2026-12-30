package icons

import "testing"

func TestUserIconRegistry(t *testing.T) {
	names := IconNames()
	if len(names) < 8 {
		t.Fatalf("icon names = %v", names)
	}
	seen := make(map[string]bool, len(names))
	for _, name := range names {
		if !Has(name) || ByName(name) == nil {
			t.Fatalf("icon %q not registered", name)
		}
		if seen[name] {
			t.Fatalf("icon %q listed twice", name)
		}
		seen[name] = true
	}
	for name := range namedIcons {
		if !seen[name] {
			t.Fatalf("icon %q missing from picker list", name)
		}
	}
	if Has("no-such-icon") {
		t.Fatal("unknown icon reported present")
	}
	if ByName("no-such-icon") != Grid {
		t.Fatal("unknown icon did not fall back to grid")
	}
}
