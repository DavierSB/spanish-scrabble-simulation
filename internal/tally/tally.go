package tally

type Counts struct {
	Total          int64
	Main           int64
	Scrabbles      int64
	Points         int64
	ScrabblePoints int64
}

type Tally struct {
	Words  map[string]*Counts
	Games  int64
	Plays  int64
	Points int64
}

func New() *Tally {
	return &Tally{Words: map[string]*Counts{}}
}

func (t *Tally) AddPlay(words []string, score int, scrabble bool) {
	t.Plays++
	for i, word := range words {
		c := t.at(word)
		c.Total++
		if i == 0 {
			c.addMain(int64(score), scrabble)
		}
	}
}

func (t *Tally) AddGame(points int) {
	t.Games++
	t.Points += int64(points)
}

func (t *Tally) Merge(other *Tally) {
	t.Games += other.Games
	t.Plays += other.Plays
	t.Points += other.Points
	for word, c := range other.Words {
		t.at(word).add(c)
	}
}

func (t *Tally) at(word string) *Counts {
	c := t.Words[word]
	if c == nil {
		c = &Counts{}
		t.Words[word] = c
	}
	return c
}

func (c *Counts) addMain(score int64, scrabble bool) {
	c.Main++
	c.Points += score
	if scrabble {
		c.Scrabbles++
		c.ScrabblePoints += score
	}
}

func (c *Counts) add(other *Counts) {
	c.Total += other.Total
	c.Main += other.Main
	c.Scrabbles += other.Scrabbles
	c.Points += other.Points
	c.ScrabblePoints += other.ScrabblePoints
}
