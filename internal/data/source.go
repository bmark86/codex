package data

import (
	"context"
	"fmt"

	"codex/internal/model"
	"codex/internal/parser"
)

// Source exposes methods to retrieve lottery data.
type Source interface {
	Years(ctx context.Context, force bool) ([]int, error)
	Draws(ctx context.Context, year int, force bool) ([]model.Draw, error)
}

// LottoSource implements Source using a Fetcher and Parser.
type LottoSource struct {
	baseURL string
	fetcher *Fetcher
	parser  *parser.Parser
}

// NewLottoSource builds a new data source instance.
func NewLottoSource(baseURL string, fetcher *Fetcher, parser *parser.Parser) *LottoSource {
	return &LottoSource{baseURL: baseURL, fetcher: fetcher, parser: parser}
}

func (s *LottoSource) Years(ctx context.Context, force bool) ([]int, error) {
	body, err := s.fetcher.Fetch(ctx, s.baseURL, force)
	if err != nil {
		return nil, fmt.Errorf("fetch years: %w", err)
	}
	return s.parser.ParseYears(body)
}

func (s *LottoSource) Draws(ctx context.Context, year int, force bool) ([]model.Draw, error) {
	url := fmt.Sprintf("%s?j=%d#lottozahlen-archiv", s.baseURL, year)
	body, err := s.fetcher.Fetch(ctx, url, force)
	if err != nil {
		return nil, fmt.Errorf("fetch draws: %w", err)
	}
	return s.parser.ParseDraws(year, body)
}
