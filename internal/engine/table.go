package engine

import (
	"crypto/sha256"
	"encoding/binary"

	"github.com/domino14/macondo/ai/bot"
	"github.com/domino14/macondo/game"
	pb "github.com/domino14/macondo/gen/api/proto/macondo"
	"github.com/domino14/macondo/move"
	"github.com/domino14/macondo/movegen"
	"github.com/domino14/word-golib/tilemapping"
)

type Chooser func(g *game.Game, player int) *move.Move

type Observer func(m *move.Move, words []tilemapping.MachineWord)

func Ignore(*move.Move, []tilemapping.MachineWord) {}

func (e *Engine) NewTable() (*game.Game, error) {
	return game.NewGame(e.rules, []*pb.PlayerInfo{
		{Nickname: "a", RealName: "A"},
		{Nickname: "b", RealName: "B"},
	})
}

func (e *Engine) NewHasty(g *game.Game) (*bot.BotTurnPlayer, error) {
	b, err := bot.NewBotTurnPlayerFromGame(g, &bot.BotConfig{Config: *e.config}, pb.BotRequest_HASTY_BOT)
	if err != nil {
		return nil, err
	}
	b.MoveGenerator().(*movegen.GordonGenerator).SetGame(g)
	return b, nil
}

func Play(g *game.Game, seed uint64, index int, choose Chooser, observe Observer) error {
	g.SeedBag(gameSeed(seed, index))
	g.StartGame()
	for g.Playing() != pb.PlayState_GAME_OVER {
		if err := playTurn(g, choose(g, g.PlayerOnTurn()), observe); err != nil {
			return err
		}
	}
	return nil
}

func playTurn(g *game.Game, m *move.Move, observe Observer) error {
	if m.Action() == move.MoveTypePlay {
		words, err := g.Board().FormedWords(m)
		if err != nil {
			return err
		}
		observe(m, words)
	}
	return g.PlayMove(m, false, 0)
}

func gameSeed(seed uint64, index int) [32]byte {
	var key [16]byte
	binary.LittleEndian.PutUint64(key[:8], seed)
	binary.LittleEndian.PutUint64(key[8:], uint64(index))
	return sha256.Sum256(key[:])
}
