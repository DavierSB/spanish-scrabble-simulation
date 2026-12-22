package vocabulary

import (
	"fmt"
	"os"
	"strings"
)

type Set map[string]bool

func Load(path string) (Set, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	known := Set{}
	for _, word := range strings.Fields(string(content)) {
		known[strings.ToUpper(word)] = true
	}
	if len(known) == 0 {
		return nil, fmt.Errorf("%s no contiene palabras", path)
	}
	return known, nil
}
