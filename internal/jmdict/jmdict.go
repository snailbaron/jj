// Package jmdict implements parsing of the "New Generation" JMdict files.
//
// This format is used by the JMdict Japanese-Multilingual electronic
// dictionary project. See [The Monash Nihongo ftp Archive] index page, and
// specifically the [Dictionary Files] section.
//
// [The Monash Nihongo ftp Archive]: http://ftp.edrdg.org/pub/Nihongo/
// [Dictionary Files]: http://ftp.edrdg.org/pub/Nihongo/#dic_fil
package jmdict

import (
	"encoding/xml"
	"errors"
	"io"
	"iter"
	"regexp"
	"time"
)

var (
	entityRe = regexp.MustCompile(`<!ENTITY\s+(\S+)\s+"([^"]*)"\s*>`)
)

type Dictionary struct {
	Created  time.Time
	Version  string
	Entities map[string]string

	decoder *xml.Decoder
	err     error
}

func Read(r io.Reader) (*Dictionary, error) {
	decoder := xml.NewDecoder(r)
	decoder.Entity = make(map[string]string)

	result := &Dictionary{
		Entities: make(map[string]string),
		decoder:  decoder,
	}

	for {
		token, err := decoder.Token()
		if err != nil {
			if err == io.EOF {
				return nil, errors.New("no <JMdict> element found in source")
			}
			return nil, err
		}

		if t, ok := token.(xml.Directive); ok {
			for _, m := range entityRe.FindAllStringSubmatch(string(t), -1) {
				code, description := m[1], m[2]
				result.Entities[code] = description
				decoder.Entity[code] = code
			}
		}

		if t, ok := token.(xml.StartElement); ok {
			if t.Name.Local == "JMdict" {
				for _, attr := range t.Attr {
					switch attr.Name.Local {
					case "created":
						result.Created, err = time.Parse("2006-01-02", attr.Value)
						if err != nil {
							return nil, err
						}
					case "version":
						result.Version = attr.Value
					}
				}

				break
			}
		}
	}

	return result, nil
}

// Err returns the first non-EOF error that was encountered when reading the
// [Dictionary].
func (f *Dictionary) Err() error {
	// Ignore EOF, but not errors wrapping it, like bufio.Scanner does.
	if f.err == io.EOF {
		return nil
	}
	return f.err
}

func (f *Dictionary) Entries() iter.Seq[*Entry] {
	return func(yield func(*Entry) bool) {
		for {
			var entry Entry
			f.err = f.decoder.Decode(&entry)
			if f.err != nil || !yield(&entry) {
				return
			}
		}
	}
}

func (f *Dictionary) EnumerateEntries() iter.Seq2[int, *Entry] {
	return func(yield func(int, *Entry) bool) {
		i := 0
		for entry := range f.Entries() {
			if !yield(i, entry) {
				return
			}
			i++
		}
	}
}
