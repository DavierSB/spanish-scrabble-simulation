package engine

import (
	"github.com/rs/zerolog"

	"github.com/domino14/macondo/board"
	"github.com/domino14/macondo/config"
	"github.com/domino14/macondo/game"
)

const distribution = "spanish"

type Engine struct {
	config *config.Config
	rules  *game.GameRules
}

func New(lexiconDir, lexicon string) (*Engine, error) {
	zerolog.SetGlobalLevel(zerolog.ErrorLevel)
	data, err := linkData(lexiconDir, lexicon)
	if err != nil {
		return nil, err
	}
	c := newConfig(data, lexicon)
	rules, err := game.NewBasicGameRules(c, lexicon, board.CrosswordGameLayout, distribution,
		game.CrossScoreAndSet, game.VarClassic)
	return &Engine{config: c, rules: rules}, err
}

func newConfig(data, lexicon string) *config.Config {
	c := config.DefaultConfig()
	c.Set(config.ConfigDataPath, data)
	c.Set(config.ConfigDefaultLexicon, lexicon)
	c.Set(config.ConfigDefaultLetterDistribution, distribution)
	return c
}
