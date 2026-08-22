package kanjidic

import (
	"bufio"
	"fmt"
	"io"
	"iter"
	"os"

	"golang.org/x/text/encoding/japanese"
)

type KanjidicReader struct {
	file   *os.File
	reader io.Reader
	err    error
}

func OpenKanjidic(filename string) (*KanjidicReader, error) {
	var err error
	result := &KanjidicReader{}

	result.file, err = os.Open(filename)
	if err != nil {
		return nil, err
	}

	result.reader = japanese.EUCJP.NewDecoder().Reader(result.file)

	return result, nil
}

func (r *KanjidicReader) Close() error {
	return r.file.Close()
}

func (r *KanjidicReader) Err() error {
	if r.err == io.EOF {
		return nil
	}
	return r.err
}

func (r *KanjidicReader) Entries() iter.Seq[*Character] {
	return func(yield func(*Character) bool) {
		scanner := bufio.NewScanner(r.reader)
		for scanner.Scan() {
			line := scanner.Text()

			var char *Character
			char, r.err = parseKanjidicLine(line)
			if r.err != nil || !yield(char) {
				return
			}
		}
	}
}

func parseKanjidicLine(line string) (*Character, error) {
	return nil, fmt.Errorf("TODO")
}
