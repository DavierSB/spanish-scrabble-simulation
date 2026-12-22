package tally

import "testing"

func TestLengthCountsTiles(t *testing.T) {
	for word, want := range map[string]int{"CASA": 4, "[CH]I[RR]IAR": 6, "[LL]A": 2, "AÑO": 3} {
		if got := Length(word); got != want {
			t.Errorf("Length(%q) = %d, se esperaba %d", word, got, want)
		}
	}
}

func TestOnlyTheMainWordScores(t *testing.T) {
	a, b := New(), New()
	a.AddPlay([]string{"CASA", "SI"}, 20, false)
	b.AddPlay([]string{"SI"}, 3, false)
	a.Merge(b)
	if c := *a.Words["SI"]; c != (Counts{Total: 2, Main: 1, Points: 3}) {
		t.Errorf("SI = %+v", c)
	}
	if c := *a.Words["CASA"]; c != (Counts{Total: 1, Main: 1, Points: 20}) {
		t.Errorf("CASA = %+v", c)
	}
}

func TestRowsFilterAndOrder(t *testing.T) {
	x := New()
	x.AddPlay([]string{"CASA", "SI"}, 20, false)
	x.AddPlay([]string{"SI"}, 3, false)
	if rows := x.Rows(Query{By: "total", Top: 1}); len(rows) != 1 || rows[0].Word != "SI" {
		t.Errorf("por apariciones: %+v", rows)
	}
	if rows := x.Rows(Query{By: "points", MinLength: 3}); len(rows) != 1 || rows[0].Word != "CASA" {
		t.Errorf("por longitud: %+v", rows)
	}
}
