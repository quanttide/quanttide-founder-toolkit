package quanttidefounder

import "testing"

func TestVersion(t *testing.T) {
	if Version == "" {
		t.Fatal("Version 不应为空")
	}
}
