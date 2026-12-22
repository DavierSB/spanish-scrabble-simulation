package engine

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
)

func Root() string {
	_, file, _, _ := runtime.Caller(0)
	return filepath.Dir(filepath.Dir(filepath.Dir(file)))
}

func linkData(lexiconDir, lexicon string) (string, error) {
	source, err := filepath.Abs(lexiconDir)
	if err != nil {
		return "", err
	}
	if err := requireLexicon(source, lexicon); err != nil {
		return "", err
	}
	data := filepath.Join(Root(), "data")
	for name, target := range dataLinks(source) {
		if err := relink(filepath.Join(data, name), target); err != nil {
			return "", err
		}
	}
	return data, nil
}

func requireLexicon(dir, lexicon string) error {
	for _, extension := range []string{".kwg", ".klv2"} {
		path := filepath.Join(dir, lexicon+extension)
		if _, err := os.Stat(path); err != nil {
			return fmt.Errorf("falta %s: el léxico no se distribuye con este repositorio (ver lexicon/README.md)", path)
		}
	}
	return nil
}

func dataLinks(lexiconDir string) map[string]string {
	macondo := filepath.Join(Root(), "third_party", "macondo", "data")
	return map[string]string{
		"lexica/gaddag":       lexiconDir,
		"letterdistributions": filepath.Join(macondo, "letterdistributions"),
		"strategy":            filepath.Join(macondo, "strategy"),
	}
}

func relink(path, target string) error {
	if current, err := os.Readlink(path); err == nil && current == target {
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if err := os.Remove(path); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return os.Symlink(target, path)
}
