package main

import (
	"cmp"
	"os"
	"slices"
	"sync"

	"gamesimulation/internal/engine"
	"gamesimulation/internal/parallel"
	"gamesimulation/internal/vocabulary"
)

func playAll(e *engine.Engine, known vocabulary.Set, o options) ([]result, error) {
	var mu sync.Mutex
	var results []result
	add := func(r result) {
		mu.Lock()
		defer mu.Unlock()
		results = append(results, r)
	}
	err := parallel.Run(o.games, o.workers, os.Stderr, func() parallel.Worker {
		return func(next func() (int, bool)) error { return playSome(e, known, o.seed, next, add) }
	})
	slices.SortFunc(results, func(a, b result) int { return cmp.Compare(a.Game, b.Game) })
	return results, err
}

func playSome(e *engine.Engine, known vocabulary.Set, seed uint64, next func() (int, bool), add func(result)) error {
	t, err := newTable(e, known)
	if err != nil {
		return err
	}
	for i, ok := next(); ok; i, ok = next() {
		r, err := t.play(seed, i)
		if err != nil {
			return err
		}
		add(r)
	}
	return nil
}
