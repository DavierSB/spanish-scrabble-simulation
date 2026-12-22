package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"gamesimulation/internal/engine"
	"gamesimulation/internal/vocabulary"
)

type options struct {
	games      int
	workers    int
	seed       uint64
	lexicon    string
	lexiconDir string
	vocabulary string
	out        string
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run() error {
	o := parse()
	if o.games < 1 || o.workers < 1 {
		return errors.New("-games y -workers deben ser positivos")
	}
	known, err := vocabulary.Load(o.vocabulary)
	if err != nil {
		return err
	}
	e, err := engine.New(o.lexiconDir, o.lexicon)
	if err != nil {
		return err
	}
	results, err := playAll(e, known, o)
	if err != nil {
		return err
	}
	printSummary(os.Stdout, len(known), results)
	return save(o.out, results)
}

func parse() options {
	var o options
	flag.IntVar(&o.games, "games", 2000, "partidas que se simulan")
	flag.IntVar(&o.workers, "workers", max(runtime.NumCPU()/2, 1), "partidas en paralelo (no cambia el resultado)")
	flag.Uint64Var(&o.seed, "seed", 1, "semilla")
	flag.StringVar(&o.lexicon, "lexicon", "FILE2017", "nombre del léxico")
	flag.StringVar(&o.lexiconDir, "lexicon-dir", filepath.Join(engine.Root(), "lexicon"), "carpeta del léxico")
	flag.StringVar(&o.vocabulary, "vocabulary", "", "palabras que conoce el jugador limitado, una por línea")
	flag.StringVar(&o.out, "out", "", "archivo CSV con el resultado de cada partida (sin palabras)")
	flag.Parse()
	return o
}
