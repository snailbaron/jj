package kanjidic

import (
	"fmt"
	"strconv"
	"strings"
)

func parseHex(s string) (int, error) {
	x, err := strconv.ParseInt(s, 16, 0)
	if err != nil {
		return 0, err
	}
	return int(x), nil
}

type Record struct {
	Kanji string

	// JIS ku-ten coding
	JISKuTen int

	CodePoint rune
}

func ParseRecord(s string) (*Record, error) {
	fs := strings.Fields()
	if len(fs) < 2 {
		return nil, fmt.Errorf(
			"record must contain at least 2 fields, got %q", s)
	}

	var err error

	r := Record{}
	r.Kanji = fs[0]
	r.JISKuTen, err = strconv.ParseInt(fs[1], 16, 0)

	for _, f := range fs[2:] {
		switch f[0] {

		// Unicode code-point
		case 'U':
			n, err := strconv.ParseInt(f[1:], 16, 32)
			if err != nil {
				return nil, err
			}
			r.CodePoint = rune(n)

		// Classical radical, the one indicated in the JIS漢字字典 (日本規格協会)
		case 'B':

		}
	}
}
