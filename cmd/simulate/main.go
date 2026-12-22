package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gamesimulation/internal/engine"
	"gamesimulation/internal/tally"
)

type options struct {
	games      int
	workers    int
	seed       uint64
	lexicon    string
	lexiconDir string
	words      string
	query      tally.Query
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	o := parse()
	if err := o.validate(); err != nil {
		return err
	}
	e, err := engine.New(o.lexiconDir, o.lexicon)
	if err != nil {
		return err
	}
	result, err := simulate(e, o)
	if err != nil {
		return err
	}
	result.PrintSummary(os.Stdout)
	return o.save(result)
}

func parse() options {
	var o options
	flag.IntVar(&o.games, "games", 10000, "partidas que se simulan")
	flag.IntVar(&o.workers, "workers", max(runtime.NumCPU()/2, 1), "partidas en paralelo (no cambia el resultado)")
	flag.Uint64Var(&o.seed, "seed", 1, "semilla: la misma semilla da siempre las mismas partidas")
	flag.StringVar(&o.lexicon, "lexicon", "FILE2017", "nombre del léxico (archivos .kwg y .klv2)")
	flag.StringVar(&o.lexiconDir, "lexicon-dir", filepath.Join(engine.Root(), "lexicon"), "carpeta del léxico")
	flag.StringVar(&o.words, "words", "", "archivo CSV donde guardar las palabras con sus frecuencias (- = pantalla)")
	flag.StringVar(&o.query.By, "by", "total", "orden de la lista de palabras: "+tally.MetricNames())
	flag.IntVar(&o.query.Top, "top", 0, "solo las N primeras palabras (0 = todas)")
	flag.Int64Var(&o.query.Min, "min", 0, "solo palabras con al menos este valor en -by")
	flag.IntVar(&o.query.MinLength, "min-length", 0, "longitud mínima, en fichas")
	flag.IntVar(&o.query.MaxLength, "max-length", 0, "longitud máxima, en fichas (0 = sin límite)")
	flag.Parse()
	return o
}

func (o options) validate() error {
	if o.games < 1 || o.workers < 1 {
		return errors.New("-games y -workers deben ser positivos")
	}
	return o.query.Validate()
}

func (o options) save(t *tally.Tally) error {
	switch o.words {
	case "":
		return nil
	case "-":
		fmt.Println()
		return tally.WriteCSV(os.Stdout, t.Rows(o.query))
	}
	file, err := os.Create(o.words)
	if err != nil {
		return err
	}
	return errors.Join(tally.WriteCSV(file, t.Rows(o.query)), file.Close())
}
