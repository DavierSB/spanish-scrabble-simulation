package tally

import (
	"cmp"
	"encoding/csv"
	"fmt"
	"io"
	"maps"
	"slices"
	"strconv"
	"strings"
)

type Row struct {
	Word string
	Counts
}

type Query struct {
	By        string
	Top       int
	Min       int64
	MinLength int
	MaxLength int
}

var metrics = map[string]func(Counts) int64{
	"total":     func(c Counts) int64 { return c.Total },
	"main":      func(c Counts) int64 { return c.Main },
	"scrabbles": func(c Counts) int64 { return c.Scrabbles },
	"points":    func(c Counts) int64 { return c.Points },
}

func MetricNames() string {
	return strings.Join(slices.Sorted(maps.Keys(metrics)), ", ")
}

func (q Query) Validate() error {
	if metrics[q.By] == nil {
		return fmt.Errorf("orden desconocido %q: se admite %s", q.By, MetricNames())
	}
	return nil
}

func (t *Tally) Rows(q Query) []Row {
	metric := metrics[q.By]
	var rows []Row
	for word, c := range t.Words {
		if q.accepts(word, metric(*c)) {
			rows = append(rows, Row{word, *c})
		}
	}
	slices.SortFunc(rows, func(a, b Row) int {
		return cmp.Or(cmp.Compare(metric(b.Counts), metric(a.Counts)), cmp.Compare(a.Word, b.Word))
	})
	if q.Top > 0 && q.Top < len(rows) {
		return rows[:q.Top]
	}
	return rows
}

func (q Query) accepts(word string, value int64) bool {
	n := Length(word)
	return value >= q.Min && n >= q.MinLength && (q.MaxLength == 0 || n <= q.MaxLength)
}

func Length(word string) int {
	n, inside := 0, false
	for _, r := range word {
		switch {
		case r == '[':
			n, inside = n+1, true
		case r == ']':
			inside = false
		case !inside:
			n++
		}
	}
	return n
}

func WriteCSV(w io.Writer, rows []Row) error {
	out := csv.NewWriter(w)
	header := []string{"word", "total_appearances", "main_appearances", "main_bingo_appearances", "main_points", "main_bingo_points"}
	if err := out.Write(header); err != nil {
		return err
	}
	for _, r := range rows {
		if err := out.Write(r.fields()); err != nil {
			return err
		}
	}
	out.Flush()
	return out.Error()
}

func (r Row) fields() []string {
	fields := []string{r.Word}
	for _, n := range []int64{r.Total, r.Main, r.Scrabbles, r.Points, r.ScrabblePoints} {
		fields = append(fields, strconv.FormatInt(n, 10))
	}
	return fields
}
