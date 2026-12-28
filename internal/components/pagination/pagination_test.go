package pagination

import (
	"slices"
	"testing"
)

func TestPageItems(t *testing.T) {
	if got := pageItems(7, 4); !slices.Equal(got, []int{1, 2, 3, 4, 5, 6, 7}) {
		t.Fatalf("small total = %v", got)
	}
	if got := pageItems(10, 1); !slices.Equal(got, []int{1, 2, -3, 10}) {
		t.Fatalf("first page = %v", got)
	}
	if got := pageItems(10, 5); !slices.Equal(got, []int{1, -2, 4, 5, 6, -7, 10}) {
		t.Fatalf("middle page = %v", got)
	}
	if got := pageItems(10, 10); !slices.Equal(got, []int{1, -2, 9, 10}) {
		t.Fatalf("last page = %v", got)
	}
}
