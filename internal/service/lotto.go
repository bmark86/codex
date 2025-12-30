package service

import (
	"context"
	"errors"
	"fmt"

	"codex/internal/data"
	"codex/internal/model"
)

// LottoService orchestrates access to data source and statistics.
type LottoService struct {
	source data.Source
}

// NewLottoService builds a new LottoService.
func NewLottoService(source data.Source) *LottoService {
	return &LottoService{source: source}
}

// Years returns available years.
func (s *LottoService) Years(ctx context.Context, force bool) ([]int, error) {
	years, err := s.source.Years(ctx, force)
	if err != nil {
		return nil, err
	}
	if len(years) == 0 {
		return nil, errors.New("no years found")
	}
	return years, nil
}

// Draws returns draws and stats for a specific year.
func (s *LottoService) Draws(ctx context.Context, year int, top int, force bool) (model.DrawsResponse, error) {
	years, err := s.Years(ctx, force)
	if err != nil {
		return model.DrawsResponse{}, err
	}
	if !containsYear(years, year) {
		return model.DrawsResponse{}, fmt.Errorf("year %d not found", year)
	}

	draws, err := s.source.Draws(ctx, year, force)
	if err != nil {
		return model.DrawsResponse{}, err
	}

	stats := ComputeStats(draws, top)
	return model.DrawsResponse{Year: year, Draws: draws, Stats: stats}, nil
}

func containsYear(years []int, target int) bool {
	for _, y := range years {
		if y == target {
			return true
		}
	}
	return false
}
