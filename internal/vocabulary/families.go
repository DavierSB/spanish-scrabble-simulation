package vocabulary

import (
	"encoding/csv"
	"fmt"
	"maps"
	"os"
	"slices"
	"strings"
)

type Families map[string][]string

var digraphs = strings.NewReplacer("[CH]", "C", "[LL]", "L", "[RR]", "R")

func Key(word string) string {
	var key strings.Builder
	for _, part := range strings.SplitAfter(word, "]") {
		plain, digraph, found := strings.Cut(part, "[")
		key.WriteString(strings.ToLower(plain))
		if found {
			key.WriteString(digraphs.Replace("[" + digraph))
		}
	}
	return key.String()
}

func LoadFamilies(paths []string) (Families, error) {
	families := Families{}
	for _, path := range paths {
		rows, err := readCSV(path)
		if err != nil {
			return nil, err
		}
		for _, row := range rows {
			family := path + "/" + row[1]
			families[family] = append(families[family], row[0])
		}
	}
	return families, nil
}

func readCSV(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	rows, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if len(rows) == 0 {
		return nil, fmt.Errorf("%s está vacío", path)
	}
	return rows[1:], nil
}

func (f Families) restrictTo(observed map[string]int64) Families {
	kept, grouped := Families{}, map[string]bool{}
	for family, words := range f {
		for _, word := range words {
			if _, ok := observed[word]; ok {
				kept[family] = append(kept[family], word)
				grouped[word] = true
			}
		}
	}
	for word := range observed {
		if !grouped[word] {
			kept["/"+word] = []string{word}
		}
	}
	return kept
}

func (f Families) names() []string {
	return slices.Sorted(maps.Keys(f))
}
