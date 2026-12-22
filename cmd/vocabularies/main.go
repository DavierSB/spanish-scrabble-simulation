package main

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"gamesimulation/internal/vocabulary"
)

var columns = map[string]int{"total": 1, "points": 4}

type options struct {
	words    string
	families string
	by       string
	percents string
	out      string
}

func main() {
	if err := run(parse()); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func parse() options {
	var o options
	flag.StringVar(&o.words, "words", "", "CSV de palabras escrito por simulate")
	flag.StringVar(&o.families, "families", "", "CSV de familias (palabra, familia), separados por comas")
	flag.StringVar(&o.by, "by", "total", "peso de cada familia: total (apariciones) o points (puntos)")
	flag.StringVar(&o.percents, "percents", "0,25,50,75,90", "porcentajes del peso total que cubre cada vocabulario")
	flag.StringVar(&o.out, "out", "out", "carpeta donde guardar los vocabularios")
	flag.Parse()
	return o
}

func run(o options) error {
	column, ok := columns[o.by]
	if !ok {
		return fmt.Errorf("peso desconocido %q: se admite total o points", o.by)
	}
	observed, err := vocabulary.LoadObserved(o.words, column)
	if err != nil {
		return err
	}
	families, err := loadFamilies(o.families)
	if err != nil {
		return err
	}
	for _, percent := range strings.Split(o.percents, ",") {
		if err := write(o, observed, families, percent); err != nil {
			return err
		}
	}
	return nil
}

func loadFamilies(paths string) (vocabulary.Families, error) {
	if paths == "" {
		return vocabulary.Families{}, nil
	}
	return vocabulary.LoadFamilies(strings.Split(paths, ","))
}

func write(o options, observed *vocabulary.Observed, families vocabulary.Families, percent string) error {
	value, err := strconv.ParseFloat(percent, 64)
	if err != nil {
		return err
	}
	words := observed.Covering(families, value)
	path := filepath.Join(o.out, fmt.Sprintf("%s-%s.txt", o.by, percent))
	if err := os.MkdirAll(o.out, 0o755); err != nil {
		return err
	}
	fmt.Printf("%-30s %d palabras\n", path, len(words))
	return os.WriteFile(path, []byte(strings.Join(words, "\n")+"\n"), 0o644)
}
