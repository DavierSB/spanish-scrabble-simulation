package vocabulary

import (
	"slices"
	"testing"
)

func TestKeyCollapsesDigraphs(t *testing.T) {
	for word, want := range map[string]string{"[CH]I[RR]IAR": "CiRiar", "AÑO": "año", "CA[LL]E": "caLe"} {
		if got := Key(word); got != want {
			t.Errorf("Key(%q) = %q, se esperaba %q", word, got, want)
		}
	}
}

func TestCoveringAddsWholeFamiliesByWeight(t *testing.T) {
	o := &Observed{
		names:  map[string]string{"gato": "GATO", "gata": "GATA", "perro": "PERRO", "si": "SI"},
		values: map[string]int64{"gato": 50, "gata": 10, "perro": 30, "si": 10},
	}
	families := Families{"gato": {"gato", "gata", "gatos"}}
	if got := o.Covering(families, 60); !slices.Equal(got, []string{"GATA", "GATO", "SI"}) {
		t.Errorf("60%%: %v", got)
	}
	if got := o.Covering(families, 0); !slices.Equal(got, []string{"SI"}) {
		t.Errorf("0%%: %v", got)
	}
}
