package kanjidic

import (
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

func parseHex(s string) (int, error) {
	x, err := strconv.ParseInt(s, 16, 0)
	if err != nil {
		return 0, err
	}
	return int(x), nil
}

func cutWord(s string) (word, after string) {
	s = strings.TrimLeftFunc(s, unicode.IsSpace)

	ind := strings.IndexFunc(s, unicode.IsSpace)
	if ind == -1 {
		return s, ""
	}

	return s[:ind], strings.TrimLeftFunc(s[ind:], unicode.IsSpace)
}

//func readIntField(
//	s, fieldName string,
//) (result int, after string, ok bool, err error) {
//	afterFieldName, ok := strings.CutPrefix(s, fieldName)
//	if !ok {
//		return 0, "", false, nil
//	}
//
//	strings.IndexFunc(after, unicode.IsSpace)
//
//	if !strings.HasPrefix(s, fieldName) {
//		return 0, false, nil
//	}
//
//	strconv.Atoi(s[len(fieldName):])
//
//}

type Record struct {
	Kanji string

	// JIS ku-ten coding
	JISKuTen  int
	CodePoint rune
	// Nelson classical radical, the one indicated in the JIS漢字字典
	// (日本規格協会).
	ClassicalRadical int
	NelsonRadical    int
	Grade            Grade

	// The stroke count of the kanji. If more than one, the first is considered
	// the accepted count, while subsequent ones are common miscounts. (See the
	// section later in this document on counting strokes for some of the rules
	// applied especially to radicals.)
	StrokeCounts []int

	// The 2,501 most-used characters have a ranking which expresses the
	// relative frequency of occurrence of a character in modern Japanese. The
	// data is based on an analysis of word frequencies in the Mainichi Shimbun
	// over 4 years by Alexandre Girardi. Note: (a) these frequencies are
	// biased towards words and kanji used in newspaper articles, and (b) the
	// relative frequencies for the last few hundred kanji so graded is quite
	// imprecise.
	FrequencyRank int
}

func ParseRecord(recordString string) (r *Record, err error) {
	r = &Record{}
	s := strings.TrimSpace(recordString)

	r.Kanji, s = cutWord(s)
	if r.Kanji == "" {
		return nil, fmt.Errorf(
			"bad record %q: must begin with kanji", recordString)
	}

	var jisKuTenString string
	jisKuTenString, s = cutWord(s)
	if jisKuTenString == "" {
		return nil, fmt.Errorf(
			"bad record %q: must contain JIS ku-ten coding after kanji",
			recordString)
	}
	r.JISKuTen, err = parseHex(jisKuTenString)
	if err != nil {
		return nil, fmt.Errorf(
			"bad record %q: JIS ku-ten coding is not a number: %w",
			recordString, err)
	}

	for len(s) > 0 {
		switch s[0] {
		// Unicode code-point
		case 'U':
			var word string
			word, s = cutWord(s)
			n, err := strconv.ParseInt(word[1:], 16, 32)
			if err != nil {
				return nil, fmt.Errorf(
					"bad record %q: not a hex number in %q: %w",
					recordString, word, err)
			}
			r.CodePoint = rune(n)

		// Classical radical, the one indicated in the JIS漢字字典 (日本規格協会)

		case 'B':
			var word string
			word, s = cutWord(s)
			n, err := strconv.Atoi(word[1:])
			if err != nil {
				return nil, fmt.Errorf(
					"bad record %q: not a number in %q: %w",
					recordString, word, err)
			}
			r.ClassicalRadical = n

		case 'C':
			var word string
			word, s = cutWord(s)
			n, err := strconv.Atoi(word[1:])
			if err != nil {
				return nil, fmt.Errorf(
					"bad record %q: not a number in %q: %w",
					recordString, word, err)
			}
			r.NelsonRadical = n

		case 'G':
			var word string
			word, s = cutWord(s)
			n, err := strconv.Atoi(word[1:])
			if err != nil {
				return nil, fmt.Errorf(
					"bad record %q: not a number in %q: %w",
					recordString, word, err)
			}
			r.Grade = Grade(n)

		case 'S':
			var word string
			word, s = cutWord(s)
			n, err := strconv.Atoi(word[1:])
			if err != nil {
				return nil, fmt.Errorf(
					"bad record %q: not a number in %q: %w",
					recordString, word, err)
			}
			r.StrokeCounts = append(r.StrokeCounts, n)
		}
	}

	return nil, nil
}
