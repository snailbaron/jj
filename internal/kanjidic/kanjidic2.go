package kanjidic

import (
	"encoding/xml"
	"fmt"
	"io"
	"iter"
	"os"
)

type Kanjidic2Reader struct {
	file    *os.File
	decoder *xml.Decoder
	err     error

	FileVersion     int
	DatabaseVersion DatabaseVersion
	DateOfCreation  Date
}

func OpenKanjidic2(filename string) (*Kanjidic2Reader, error) {
	var err error
	result := &Kanjidic2Reader{}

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

func (r *Kanjidic2Reader) Close() error {
	return r.file.Close()
}

func (r *Kanjidic2Reader) Err() error {
	if r.err == io.EOF {
		return nil
	}
	return r.err
}

func (r *Kanjidic2Reader) Entries() iter.Seq[*Character] {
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
