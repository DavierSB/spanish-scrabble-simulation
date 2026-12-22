package main

import (
	"github.com/domino14/macondo/ai/bot"
	aiturnplayer "github.com/domino14/macondo/ai/turnplayer"
	"github.com/domino14/macondo/game"
	"github.com/domino14/macondo/move"

	"gamesimulation/internal/engine"
	"gamesimulation/internal/vocabulary"
)

const allCandidates = 1_000_000

type table struct {
	game    *game.Game
	full    *bot.BotTurnPlayer
	limited *bot.BotTurnPlayer
	known   vocabulary.Set
}

func newTable(e *engine.Engine, known vocabulary.Set) (*table, error) {
	g, err := e.NewTable()
	if err != nil {
		return nil, err
	}
	full, err := e.NewHasty(g)
	if err != nil {
		return nil, err
	}
	limited, err := e.NewHasty(g)
	return &table{game: g, full: full, limited: limited, known: known}, err
}

func (t *table) play(seed uint64, index int) (result, error) {
	r := result{Game: index, LimitedSeat: 1 - index%2}
	choose := func(g *game.Game, player int) *move.Move {
		if player != r.LimitedSeat {
			return aiturnplayer.GenBestStaticTurn(g, t.full, player)
		}
		return t.chooseLimited(&r)
	}
	if err := engine.Play(t.game, seed, index, choose, engine.Ignore); err != nil {
		return r, err
	}
	r.LimitedScore = t.game.PointsFor(r.LimitedSeat)
	r.FullScore = t.game.PointsFor(1 - r.LimitedSeat)
	return r, nil
}

func (t *table) chooseLimited(r *result) *move.Move {
	r.Turns++
	candidates := t.limited.GenerateMoves(allCandidates)
	for i, m := range candidates {
		if m.Action() == move.MoveTypePlay && !t.knows(m) {
			continue
		}
		r.record(candidates, i, m.Action() != move.MoveTypePlay && !t.knowsAny(candidates[i:]))
		return m
	}
	r.NoPlay++
	return move.NewPassMove(nil, t.game.Alphabet())
}

func (t *table) knowsAny(moves []*move.Move) bool {
	for _, m := range moves {
		if m.Action() == move.MoveTypePlay && t.knows(m) {
			return true
		}
	}
	return false
}

func (t *table) knows(m *move.Move) bool {
	words, err := t.game.Board().FormedWords(m)
	if err != nil {
		return false
	}
	for _, w := range words {
		if !t.known[w.UserVisible(t.game.Alphabet())] {
			return false
		}
	}
	return true
}
