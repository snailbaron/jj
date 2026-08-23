package jmnedict

import (
	"encoding/xml"
	"fmt"
	"io"
	"iter"
	"strings"
	"unicode"
)

type Dictionary struct {
	Entities map[string]string

	decoder *xml.Decoder
	err     error
}

func Read(r io.Reader) (*Dictionary, error) {
	decoder := xml.NewDecoder(r)
	decoder.Entity = make(map[string]string)

	result := &Dictionary{decoder: decoder, Entities: make(map[string]string)}

	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			return nil, fmt.Errorf("no <JMnedict> element found in source")
		}
		if err != nil {
			return nil, err
		}

		if directive, ok := tok.(xml.Directive); ok {
			s := string(directive)
			s, hasPrefix := strings.CutPrefix(s, "DOCTYPE JMnedict [")
			s, hasSuffix := strings.CutSuffix(s, "]")
			if !hasPrefix || !hasSuffix {
				continue
			}

			entities, err := decodeEntities(s)
			if err != nil {
				return nil, err
			}

			for name, value := range entities {
				result.Entities[name] = value
				decoder.Entity[name] = name
			}
		}

		if el, ok := tok.(xml.StartElement); ok {
			if el.Name.Local == "JMnedict" {
				break
			}
		}
	}

	return result, nil
}

func (d *Dictionary) Err() error {
	if d.err == io.EOF {
		return nil
	}
	return d.err
}

func (d *Dictionary) Entries() iter.Seq[*Entry] {
	return func(yield func(*Entry) bool) {
		for {
			var entry Entry
			d.err = d.decoder.Decode(&entry)
			if d.err != nil || !yield(&entry) {
				return
			}
		}
	}
}

func cutWords(s string, n int) (words []string, after string) {
	if n <= 0 {
		return []string{}, s
	}

	words = make([]string, n)
	for i := range n {
		s = strings.TrimLeftFunc(s, unicode.IsSpace)
		if s == "" {
			break
		}

		end := strings.IndexFunc(s, unicode.IsSpace)
		if end < 0 {
			end = len(s)
		}

		words[i] = s[:end]
		s = s[end:]
	}

	return words, strings.TrimLeftFunc(s, unicode.IsSpace)
}

func decodeEntities(s string) (map[string]string, error) {
	entities := make(map[string]string)

	decoder := xml.NewDecoder(strings.NewReader(s))
	for {
		tok, err := decoder.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}

		if directive, ok := tok.(xml.Directive); ok {
			s := string(directive)

			words, s := cutWords(s, 2)
			first, second := words[0], words[1]

			if first == "ENTITY" {
				entities[second] = strings.Trim(s, `"`)
			}
		}
	}

	return entities, nil
}
