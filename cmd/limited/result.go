package main

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/domino14/macondo/move"
)

type result struct {
	Game         int
	LimitedSeat  int
	FullScore    int
	LimitedScore int
	Turns        int
	Downgraded   int
	NoPlay       int
	EquityLost   float64
}

func (r *result) record(candidates []*move.Move, chosen int, noPlay bool) {
	if chosen > 0 {
		r.Downgraded++
	}
	if noPlay {
		r.NoPlay++
	}
	r.EquityLost += candidates[0].Equity() - candidates[chosen].Equity()
}

func printSummary(w io.Writer, words int, results []result) {
	var sum result
	won, tied := 0, 0
	for _, r := range results {
		sum.add(r)
		if r.LimitedScore > r.FullScore {
			won++
		} else if r.LimitedScore == r.FullScore {
			tied++
		}
	}
	games, turns := float64(len(results)), float64(max(sum.Turns, 1))
	fmt.Fprintf(w, "palabras conocidas             %d\n", words)
	fmt.Fprintf(w, "partidas                       %d\n", len(results))
	fmt.Fprintf(w, "puntos del limitado            %.1f\n", float64(sum.LimitedScore)/games)
	fmt.Fprintf(w, "puntos de HastyBot             %.1f\n", float64(sum.FullScore)/games)
	fmt.Fprintf(w, "diferencia                     %.1f\n", float64(sum.FullScore-sum.LimitedScore)/games)
	fmt.Fprintf(w, "ganadas por el limitado        %.1f%%\n", 100*float64(won)/games)
	fmt.Fprintf(w, "empates                        %.1f%%\n", 100*float64(tied)/games)
	fmt.Fprintf(w, "turnos con jugada peor         %.1f%%\n", 100*float64(sum.Downgraded)/turns)
	fmt.Fprintf(w, "turnos sin jugada conocida     %.1f%%\n", 100*float64(sum.NoPlay)/turns)
	fmt.Fprintf(w, "equity perdida por turno       %.2f\n", sum.EquityLost/turns)
}

func (r *result) add(other result) {
	r.FullScore += other.FullScore
	r.LimitedScore += other.LimitedScore
	r.Turns += other.Turns
	r.Downgraded += other.Downgraded
	r.NoPlay += other.NoPlay
	r.EquityLost += other.EquityLost
}

func save(path string, results []result) error {
	if path == "" {
		return nil
	}
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	out := csv.NewWriter(file)
	rows := [][]string{{"game", "limited_seat", "full_score", "limited_score", "turns", "downgraded", "no_play", "equity_lost"}}
	for _, r := range results {
		rows = append(rows, r.fields())
	}
	return errors.Join(out.WriteAll(rows), file.Close())
}

func (r result) fields() []string {
	var fields []string
	for _, n := range []int{r.Game, r.LimitedSeat, r.FullScore, r.LimitedScore, r.Turns, r.Downgraded, r.NoPlay} {
		fields = append(fields, strconv.Itoa(n))
	}
	return append(fields, strconv.FormatFloat(r.EquityLost, 'f', 3, 64))
}
