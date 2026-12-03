package permission

import "testing"

func TestNew(t *testing.T) {
	pkg := New()

	if pkg == nil {
		t.Fatal("expected a non-nil package")
	}
}
