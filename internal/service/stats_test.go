package service

import (
	"reflect"
	"testing"

	"codex/internal/model"
)

func TestComputeStats(t *testing.T) {
	draws := []model.Draw{
		{Numbers: []int{1, 2, 3, 4, 5, 6}, Superzahl: 1},
		{Numbers: []int{1, 2, 7, 8, 9, 10}, Superzahl: 2},
		{Numbers: []int{2, 3, 4, 5, 6, 7}, Superzahl: 1},
	}

	stats := ComputeStats(draws, 3)

	if stats.Counts[1] != 2 || stats.Counts[2] != 3 {
		t.Fatalf("unexpected counts: %+v", stats.Counts)
	}

	expectedTop := []model.TopNumber{{Number: 2, Count: 3}, {Number: 1, Count: 2}, {Number: 3, Count: 2}}
	if !reflect.DeepEqual(expectedTop, stats.Top) {
		t.Fatalf("expected top %v, got %v", expectedTop, stats.Top)
	}

	if stats.SuperzahlCounts[1] != 2 || stats.SuperzahlCounts[2] != 1 {
		t.Fatalf("unexpected superzahl counts: %+v", stats.SuperzahlCounts)
	}
}
