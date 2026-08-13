package lookup

import (
	"testing"
)

func TestFindExact(t *testing.T) {
	if !Find([]string{"Alice"}, "Alice") {
		t.Fatal("missing")
	}
}
