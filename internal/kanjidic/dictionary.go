package kanjidic

import (
	"iter"
	"path/filepath"
	"strings"
)

type Dictionary interface {
	Close() error
	Err() error
	Entries() iter.Seq[*Character]
}

func Open(filename string) (Dictionary, error) {
	if strings.ToLower(filepath.Ext(filename)) == ".xml" {
		return OpenKanjidic2(filename)
	}
	return OpenKanjidic(filename)
}
