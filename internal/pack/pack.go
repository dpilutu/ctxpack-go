package pack

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

type Snippet struct {
	ID     string
	Text   string
	Score  float64
	Tokens int
}

type Result struct {
	Text     string
	Used     int
	Budget   int
	Included []string
	Skipped  []string
}

func EstimateTokens(s string) int {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}
	return (len([]rune(s)) + 3) / 4
}

func LoadDir(dir string) ([]Snippet, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var out []Snippet
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		ext := strings.ToLower(filepath.Ext(entry.Name()))
		if ext != ".txt" && ext != ".md" {
			continue
		}
		id := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		s, err := loadFile(filepath.Join(dir, entry.Name()), id)
		if err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func loadFile(path, id string) (Snippet, error) {
	f, err := os.Open(path)
	if err != nil {
		return Snippet{}, err
	}
	defer f.Close()

	score := 1.0
	first := true
	var body strings.Builder
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if first && strings.HasPrefix(line, "score:") {
			value := strings.TrimSpace(strings.TrimPrefix(line, "score:"))
			score, err = strconv.ParseFloat(value, 64)
			if err != nil {
				return Snippet{}, fmt.Errorf("%s: bad score: %w", path, err)
			}
			first = false
			continue
		}
		first = false
		body.WriteString(line)
		body.WriteByte('\n')
	}
	if err := scanner.Err(); err != nil {
		return Snippet{}, err
	}
	text := strings.TrimRight(body.String(), "\n")
	return Snippet{ID: id, Text: text, Score: score, Tokens: EstimateTokens(text)}, nil
}
