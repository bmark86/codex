package service

import (
	"sort"

	"codex/internal/model"
)

// ComputeStats aggregates counts and top numbers from draws.
func ComputeStats(draws []model.Draw, topN int) model.Stats {
	counts := make(map[int]int, 49)
	superCounts := make(map[int]int, 10)

	for _, draw := range draws {
		for _, n := range draw.Numbers {
			counts[n]++
		}
		superCounts[draw.Superzahl]++
	}

	topNumbers := make([]model.TopNumber, 0, len(counts))
	for n := 1; n <= 49; n++ {
		if counts[n] > 0 {
			topNumbers = append(topNumbers, model.TopNumber{Number: n, Count: counts[n]})
		}
	}

	sort.Slice(topNumbers, func(i, j int) bool {
		if topNumbers[i].Count == topNumbers[j].Count {
			return topNumbers[i].Number < topNumbers[j].Number
		}
		return topNumbers[i].Count > topNumbers[j].Count
	})

	if topN > 0 && len(topNumbers) > topN {
		topNumbers = topNumbers[:topN]
	}

	return model.Stats{Counts: counts, Top: topNumbers, SuperzahlCounts: superCounts}
}
