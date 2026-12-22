package vocabulary

import (
	"cmp"
	"slices"
	"strconv"
	"unicode/utf8"
)

const alwaysKnownLength = 3

type Observed struct {
	names  map[string]string
	values map[string]int64
}

func LoadObserved(path string, column int) (*Observed, error) {
	rows, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	o := &Observed{names: map[string]string{}, values: map[string]int64{}}
	for _, row := range rows {
		value, err := strconv.ParseInt(row[column], 10, 64)
		if err != nil {
			return nil, err
		}
		key := Key(row[0])
		o.names[key], o.values[key] = row[0], value
	}
	return o, nil
}

func (o *Observed) Covering(f Families, percent float64) []string {
	known := map[string]bool{}
	for key := range o.values {
		if utf8.RuneCountInString(key) <= alwaysKnownLength {
			known[key] = true
		}
	}
	for _, key := range o.mostValuable(f.restrictTo(o.values), percent) {
		known[key] = true
	}
	return o.namesOf(known)
}

func (o *Observed) mostValuable(f Families, percent float64) (words []string) {
	weights, total := o.weigh(f)
	ranking := f.names()
	slices.SortStableFunc(ranking, func(a, b string) int { return cmp.Compare(weights[b], weights[a]) })
	var covered int64
	for _, family := range ranking {
		covered += weights[family]
		if 100*float64(covered) > percent*float64(total) {
			break
		}
		words = append(words, f[family]...)
	}
	return words
}

func (o *Observed) weigh(f Families) (weights map[string]int64, total int64) {
	weights = map[string]int64{}
	for family, words := range f {
		for _, word := range words {
			weights[family] += o.values[word]
		}
		total += weights[family]
	}
	return weights, total
}

func (o *Observed) namesOf(keys map[string]bool) []string {
	var names []string
	for key := range keys {
		names = append(names, o.names[key])
	}
	slices.Sort(names)
	return names
}
