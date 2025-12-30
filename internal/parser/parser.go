package parser

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"codex/internal/htmlutil"
	"codex/internal/model"
)

// Parser handles extraction of values from HTML pages.
type Parser struct{}

// New creates a new Parser instance.
func New() *Parser { return &Parser{} }

// ParseYears extracts available years from the archive index page.
func (p *Parser) ParseYears(htmlBytes []byte) ([]int, error) {
	doc, err := htmlutil.Parse(htmlBytes)
	if err != nil {
		return nil, fmt.Errorf("parse years: %w", err)
	}

	yearSet := map[int]struct{}{}
	var walker func(*htmlutil.Node)
	walker = func(n *htmlutil.Node) {
		if n.Type == htmlutil.ElementNode && n.Data == "option" {
			if year, ok := parseYearFromNode(n); ok {
				yearSet[year] = struct{}{}
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walker(c)
		}
	}
	walker(doc)

	years := make([]int, 0, len(yearSet))
	for y := range yearSet {
		years = append(years, y)
	}
	sort.Slice(years, func(i, j int) bool { return years[i] > years[j] })
	return years, nil
}

// ParseDraws extracts draw information for a given year.
func (p *Parser) ParseDraws(year int, htmlBytes []byte) ([]model.Draw, error) {
	doc, err := htmlutil.Parse(htmlBytes)
	if err != nil {
		return nil, fmt.Errorf("parse draws: %w", err)
	}

	var target *htmlutil.Node
	var finder func(*htmlutil.Node)
	finder = func(n *htmlutil.Node) {
		if target != nil {
			return
		}
		if n.Type == htmlutil.ElementNode && n.Data == "table" {
			if looksLikeArchiveTable(n) {
				target = n
				return
			}
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			finder(c)
		}
	}
	finder(doc)

	if target == nil {
		return nil, fmt.Errorf("archive table not found")
	}

	draws := parseDrawRows(target)
	sort.Slice(draws, func(i, j int) bool { return draws[i].Date < draws[j].Date })
	return draws, nil
}

func parseYearFromNode(n *htmlutil.Node) (int, bool) {
	for _, attr := range n.Attr {
		if attr.Key == "value" {
			if year, err := strconv.Atoi(strings.TrimSpace(attr.Val)); err == nil && year > 1900 {
				return year, true
			}
		}
	}
	text := strings.TrimSpace(extractText(n))
	if year, err := strconv.Atoi(text); err == nil && year > 1900 {
		return year, true
	}
	return 0, false
}

func looksLikeArchiveTable(table *htmlutil.Node) bool {
	// Check for header cells containing the words Datum and SZ.
	var containsDate, containsSZ bool
	for tr := table.FirstChild; tr != nil; tr = tr.NextSibling {
		if tr.Type == htmlutil.ElementNode && tr.Data == "thead" {
			for row := tr.FirstChild; row != nil; row = row.NextSibling {
				if row.Type == htmlutil.ElementNode && row.Data == "tr" {
					for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
						if cell.Type == htmlutil.ElementNode && (cell.Data == "th" || cell.Data == "td") {
							text := strings.ToLower(extractText(cell))
							if strings.Contains(text, "datum") {
								containsDate = true
							}
							if strings.Contains(text, "sz") {
								containsSZ = true
							}
						}
					}
				}
			}
		}
	}
	return containsDate && containsSZ
}

func parseDrawRows(table *htmlutil.Node) []model.Draw {
	var draws []model.Draw
	var body *htmlutil.Node
	for n := table.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == htmlutil.ElementNode && n.Data == "tbody" {
			body = n
			break
		}
	}
	if body == nil {
		body = table
	}

	for row := body.FirstChild; row != nil; row = row.NextSibling {
		if row.Type != htmlutil.ElementNode || row.Data != "tr" {
			continue
		}
		cells := collectCells(row)
		if len(cells) < 8 {
			continue
		}
		draw, ok := buildDraw(cells)
		if ok {
			draws = append(draws, draw)
		}
	}
	return draws
}

func collectCells(row *htmlutil.Node) []string {
	var cells []string
	for cell := row.FirstChild; cell != nil; cell = cell.NextSibling {
		if cell.Type == htmlutil.ElementNode && (cell.Data == "td" || cell.Data == "th") {
			text := strings.TrimSpace(extractText(cell))
			if text != "" {
				cells = append(cells, text)
			}
		}
	}
	return cells
}

func buildDraw(cells []string) (model.Draw, bool) {
	dateStr := cells[0]
	weekday := cells[1]
	numbers := make([]int, 0, 6)

	for i := 2; i < len(cells) && len(numbers) < 6; i++ {
		n, err := strconv.Atoi(strings.TrimLeft(cells[i], "0"))
		if err != nil {
			return model.Draw{}, false
		}
		if n == 0 {
			return model.Draw{}, false
		}
		numbers = append(numbers, n)
	}

	if len(numbers) != 6 {
		return model.Draw{}, false
	}

	superIdx := 2 + len(numbers)
	if superIdx >= len(cells) {
		return model.Draw{}, false
	}
	superzahl, err := strconv.Atoi(strings.TrimSpace(cells[superIdx]))
	if err != nil || superzahl < 0 || superzahl > 9 {
		return model.Draw{}, false
	}

	if !validNumbers(numbers) {
		return model.Draw{}, false
	}

	parsedDate, err := time.Parse("02.01.2006", dateStr)
	if err != nil {
		return model.Draw{}, false
	}

	return model.Draw{
		Date:      parsedDate.Format("2006-01-02"),
		Weekday:   weekday,
		Numbers:   numbers,
		Superzahl: superzahl,
	}, true
}

func validNumbers(nums []int) bool {
	seen := make(map[int]struct{}, len(nums))
	for _, n := range nums {
		if n < 1 || n > 49 {
			return false
		}
		if _, exists := seen[n]; exists {
			return false
		}
		seen[n] = struct{}{}
	}
	return true
}

func extractText(n *htmlutil.Node) string {
	if n.Type == htmlutil.TextNode {
		return n.Data
	}
	var b strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		b.WriteString(extractText(c))
	}
	return b.String()
}
