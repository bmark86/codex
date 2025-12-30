package parser

import (
    "os"
    "path/filepath"
    "testing"
)

func TestParseYears(t *testing.T) {
    p := New()
    data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "archive_index.html"))
    if err != nil {
        t.Fatalf("read fixture: %v", err)
    }
    years, err := p.ParseYears(data)
    if err != nil {
        t.Fatalf("ParseYears error: %v", err)
    }

    expected := []int{2025, 2024, 2023}
    if len(years) != len(expected) {
        t.Fatalf("expected %d years, got %d", len(expected), len(years))
    }
    for i, y := range expected {
        if years[i] != y {
            t.Fatalf("expected year %d at position %d, got %d", y, i, years[i])
        }
    }
}

func TestParseDraws(t *testing.T) {
    p := New()
    data, err := os.ReadFile(filepath.Join("..", "..", "testdata", "archive_2024.html"))
    if err != nil {
        t.Fatalf("read fixture: %v", err)
    }

    draws, err := p.ParseDraws(2024, data)
    if err != nil {
        t.Fatalf("ParseDraws error: %v", err)
    }
    if len(draws) != 3 {
        t.Fatalf("expected 3 valid draws, got %d", len(draws))
    }

    first := draws[0]
    if first.Date != "2024-01-03" || first.Weekday != "Mi" {
        t.Fatalf("unexpected first draw: %+v", first)
    }
    expectedNumbers := []int{1, 5, 17, 25, 33, 46}
    for i, n := range expectedNumbers {
        if first.Numbers[i] != n {
            t.Fatalf("expected number %d at %d got %d", n, i, first.Numbers[i])
        }
    }
    if first.Superzahl != 7 {
        t.Fatalf("expected superzahl 7, got %d", first.Superzahl)
    }
}
