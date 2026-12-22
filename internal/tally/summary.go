package tally

import (
	"cmp"
	"fmt"
	"io"
	"slices"
)

var tops = []int{10, 100, 1000, 10000, 50000, 100000}

func (t *Tally) PrintSummary(w io.Writer) {
	games := float64(max(t.Games, 1))
	fmt.Fprintf(w, "partidas               %d\n", t.Games)
	fmt.Fprintf(w, "jugadas por partida    %.2f\n", float64(t.Plays)/games)
	fmt.Fprintf(w, "puntos por jugador     %.1f\n", float64(t.Points)/games/2)
	fmt.Fprintf(w, "scrabbles por partida  %.2f\n", float64(t.scrabbles())/games)
	fmt.Fprintf(w, "palabras distintas     %d\n", len(t.Words))
	t.printConcentration(w)
	t.printLengths(w)
}

func (t *Tally) scrabbles() (n int64) {
	for _, c := range t.Words {
		n += c.Scrabbles
	}
	return n
}

func (t *Tally) printConcentration(w io.Writer) {
	fmt.Fprintf(w, "\n%-12s %12s %12s\n", "palabras", "% jugadas", "% puntos")
	byMain, byPoints := t.descending("main"), t.descending("points")
	for _, n := range tops {
		if n <= len(byMain) {
			fmt.Fprintf(w, "%-12d %11.1f%% %11.1f%%\n", n, share(byMain, n), share(byPoints, n))
		}
	}
}

func (t *Tally) descending(metric string) []int64 {
	var values []int64
	for _, c := range t.Words {
		values = append(values, metrics[metric](*c))
	}
	slices.SortFunc(values, func(a, b int64) int { return cmp.Compare(b, a) })
	return values
}

func share(descending []int64, n int) float64 {
	return 100 * float64(sum(descending[:n])) / float64(max(sum(descending), 1))
}

func sum(values []int64) (total int64) {
	for _, v := range values {
		total += v
	}
	return total
}

func (t *Tally) printLengths(w io.Writer) {
	var words, plays [16]int64
	for word, c := range t.Words {
		n := min(Length(word), 15)
		words[n]++
		plays[n] += c.Main
	}
	fmt.Fprintf(w, "\n%-12s %12s %12s\n", "longitud", "distintas", "% jugadas")
	for n := 2; n < len(words); n++ {
		if words[n] > 0 {
			fmt.Fprintf(w, "%-12d %12d %11.1f%%\n", n, words[n], 100*float64(plays[n])/float64(max(t.Plays, 1)))
		}
	}
}
