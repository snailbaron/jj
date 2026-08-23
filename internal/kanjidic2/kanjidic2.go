package kanjidic2

import (
	"encoding/xml"
	"fmt"
	"io"
	"iter"
	"os"
)

type Dictionary struct {
	file    *os.File
	decoder *xml.Decoder
	err     error

	FileVersion     int
	DatabaseVersion DatabaseVersion
	DateOfCreation  Date
}

func Open(filename string) (*Dictionary, error) {
	var err error
	result := &Dictionary{}

	result.file, err = os.Open(filename)
	if err != nil {
		return nil, err
	}

	result.decoder = xml.NewDecoder(result.file)

	for {
		tok, err := result.decoder.Token()
		if err != nil {
			if err == io.EOF {
				return nil, fmt.Errorf("could not find <kanjidic2> element")
			}
			return nil, err
		}

		if el, ok := tok.(xml.StartElement); ok {
			fmt.Printf("start element: %s\n", el.Name.Local)
			if el.Name.Local == "kanjidic2" {
				break
			}
		}
	}

	var header Header
	if err := result.decoder.Decode(&header); err != nil {
		return nil, err
	}

	result.FileVersion = header.FileVersion
	result.DatabaseVersion = header.DatabaseVersion
	result.DateOfCreation = header.DateOfCreation

	return result, nil
}

func (r *Dictionary) Close() error {
	return r.file.Close()
}

func (r *Dictionary) Err() error {
	if r.err == io.EOF {
		return nil
	}
	return r.err
}

func (r *Dictionary) Entries() iter.Seq[*Character] {
	return func(yield func(*Character) bool) {
		for {
			var c Character
			r.err = r.decoder.Decode(&c)
			if r.err != nil || !yield(&c) {
				return
			}
		}
	}
}
