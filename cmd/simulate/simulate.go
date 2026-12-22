package main

import (
	"os"
	"sync"

	"github.com/domino14/macondo/ai/bot"
	aiturnplayer "github.com/domino14/macondo/ai/turnplayer"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"
	"github.com/domino14/word-golib/tilemapping"

	"gamesimulation/internal/engine"
	"gamesimulation/internal/parallel"
	"gamesimulation/internal/tally"
)

func simulate(e *engine.Engine, o options) (*tally.Tally, error) {
	total := tally.New()
	var mu sync.Mutex
	merge := func(t *tally.Tally) {
		mu.Lock()
		defer mu.Unlock()
		total.Merge(t)
	}
	err := parallel.Run(o.games, o.workers, os.Stderr, func() parallel.Worker {
		return func(next func() (int, bool)) error { return selfPlay(e, o.seed, next, merge) }
	})
	return total, err
}

func selfPlay(e *engine.Engine, seed uint64, next func() (int, bool), merge func(*tally.Tally)) error {
	g, err := e.NewTable()
	if err != nil {
		return err
	}
	choose, err := hastyChooser(e, g)
	if err != nil {
		return err
	}
	t := tally.New()
	defer func() { merge(t) }()
	for i, ok := next(); ok; i, ok = next() {
		if err := engine.Play(g, seed, i, choose, recorder(g, t)); err != nil {
			return err
		}
		t.AddGame(g.PointsFor(0) + g.PointsFor(1))
	}
	return nil
}

func hastyChooser(e *engine.Engine, g *game.Game) (engine.Chooser, error) {
	var bots [2]*bot.BotTurnPlayer
	for i := range bots {
		b, err := e.NewHasty(g)
		if err != nil {
			return nil, err
		}
		bots[i] = b
	}
	return func(g *game.Game, player int) *move.Move {
		return aiturnplayer.GenBestStaticTurn(g, bots[player], player)
	}, nil
}

func recorder(g *game.Game, t *tally.Tally) engine.Observer {
	return func(m *move.Move, words []tilemapping.MachineWord) {
		visible := make([]string, len(words))
		for i, w := range words {
			visible[i] = w.UserVisible(g.Alphabet())
		}
		t.AddPlay(visible, m.Score(), m.TilesPlayed() == game.RackTileLimit)
	}
}
