package parallel

import (
	"fmt"
	"io"
	"sync/atomic"
	"time"

	"golang.org/x/sync/errgroup"
)

type Worker func(next func() (int, bool)) error

func Run(games, workers int, progress io.Writer, start func() Worker) error {
	var issued atomic.Int64
	stop := report(progress, games, &issued)
	defer stop()
	next := func() (int, bool) {
		i := int(issued.Add(1)) - 1
		return i, i < games
	}
	var group errgroup.Group
	for range workers {
		work := start()
		group.Go(func() error { return work(next) })
	}
	return group.Wait()
}

func report(w io.Writer, games int, issued *atomic.Int64) (stop func()) {
	done, begin := make(chan struct{}), time.Now()
	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				printProgress(w, min(int(issued.Load()), games), games, time.Since(begin))
			case <-done:
				return
			}
		}
	}()
	return func() { close(done) }
}

func printProgress(w io.Writer, played, games int, elapsed time.Duration) {
	rate := float64(played) / elapsed.Seconds()
	left := time.Duration(float64(games-played) / rate * float64(time.Second))
	fmt.Fprintf(w, "[%s] %d/%d partidas · %.0f por segundo · faltan %s\n",
		elapsed.Round(time.Second), played, games, rate, left.Round(time.Second))
}
