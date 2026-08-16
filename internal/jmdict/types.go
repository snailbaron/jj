package jmdict

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
)

// Entries consist of kanji elements, reading elements, general information and
// sense elements. Each entry must have at least one reading element and one
// sense element. Others are optional.
type Entry struct {
	XMLName xml.Name `xml:"entry"`

	// A unique numeric sequence number for each entry
	Number          int              `xml:"ent_seq"`
	KanjiElements   []KanjiElement   `xml:"k_ele"`
	ReadingElements []ReadingElement `xml:"r_ele"`
	LoanSources     []LoanSource     `xml:"lsource"`
	Info            []EntryInfo      `xml:"info"`
	Senses          []Sense          `xml:"sense"`
}

// The kanji element, or in its absence, the reading element, is the defining
// component of each entry. The overwhelming majority of entries will have a
// single kanji element associated with a word in Japanese. Where there are
// multiple kanji elements within an entry, they will be orthographical
// variants of the same word, either using variations in okurigana, or
// alternative and equivalent kanji. Common "mis-spellings" may be included,
// provided they are associated with appropriate information fields. Synonyms
// are not included; they may be indicated in the cross-reference field
// associated with the sense element.
type KanjiElement struct {
	// This element will contain a word or short phrase in Japanese which is
	// written using at least one non-kana character (usually kanji, but can be
	// other characters). The valid characters are kanji, kana, related
	// characters such as chouon and kurikaeshi, and in exceptional cases,
	// letters from other alphabets.
	Text string `xml:"keb"`

	// This is a coded information field related specifically to the
	// orthography of the keb, and will typically indicate some unusual
	// aspect, such as okurigana irregularity.
	Info []KanjiInfo `xml:"ke_inf"`

	// This and the equivalent re_pri field are provided to record information
	// about the relative priority of the entry, and consist of codes
	// indicating the word appears in various references which can be taken as
	// an indication of the frequency with which the word is used. This field
	// is intended for use either by applications which want to concentrate on
	// entries of a particular priority, or to generate subset files.
	//
	// The current values in this field are:
	//   - news1/2: appears in the "wordfreq" file compiled by Alexandre
	//     Girardi from the Mainichi Shimbun. (See the Monash ftp archive for a
	//     copy.) Words in the first 12,000 in that file are marked "news1" and
	//     words in the second 12,000 are marked "news2".
	//   - ichi1/2: appears in the "Ichimango goi bunruishuu", Senmon Kyouiku
	//     Publishing, Tokyo, 1998. (The entries marked "ichi2" were demoted
	//     from ichi1 because they were observed to have low frequencies in the
	//     WWW and newspapers.)
	//   - spec1 and spec2: a small number of words use this marker when they
	//     are detected as being common, but are not included in other lists.
	//   - gai1/2: common loanwords, based on the wordfreq file.
	//   - nfxx: this is an indicator of frequency-of-use ranking in the
	//     wordfreq file. "xx" is the number of the set of 500 words in which
	//     the entry can be found, with "01" assigned to the first 500, "02" to
	//     the second, and so on. (The entries with news1, ichi1, spec1, spec2
	//     and gai1 values are marked with a "(P)" in the EDICT and EDICT2
	//     files.)
	//
	// The reason both the kanji and reading elements are tagged is because
	// on occasions a priority is only associated with a particular
	// kanji/reading pair.
	Priorities []Priority `xml:"ke_pri"`
}

type KanjiInfo string

const (
	KanjiInfoAteji              KanjiInfo = "ateji"
	KanjiInfoIrregularKanji     KanjiInfo = "iK"
	KanjiInfoIrregularKana      KanjiInfo = "ik"
	KanjiInfoIrregularOkurigana KanjiInfo = "io"
	KanjiInfoOutdatedKanji      KanjiInfo = "oK"
	KanjiInfoRare               KanjiInfo = "rK"
	KanjiInfoSearchOnly         KanjiInfo = "sK"
)

// The reading element typically contains the valid readings of the word(s) in
// the kanji element using modern kanadzukai. Where there are multiple reading
// elements, they will typically be alternative readings of the kanji element.
// In the absence of a kanji element, i.e. in the case of a word or phrase
// written entirely in kana, these elements will define the entry.
type ReadingElement struct {
	// this element content is restricted to kana and related characters such xx
	// as chouon and kurikaeshi. Kana usage will be consistent between the keb
	// and reb elements; e.g. if the keb contains katakana, so too will the
	// reb.
	Text string `xml:"reb"`

	// This element, which will usually have a null value, indicates that the
	// reb, while associated with the keb, cannot be regarded as a true reading
	// of the kanji. It is typically used for words such as foreign place
	// names, gairaigo which can be in kanji or katakana, etc.
	NoKanji FlagElement `xml:"re_nokanji"`

	// This element is used to indicate when the reading only applies to a
	// subset of the keb elements in the entry. In its absence, all readings
	// apply to all kanji elements. The contents of this element must exactly
	// match those of one of the keb elements.
	RestrictedToKanji []string `xml:"re_restr"`

	// General coded information pertaining to the specific reading. Typically
	// it will be used to indicate some unusual aspect of the reading.
	Info []ReadingInfo `xml:"re_inf"`

	// See the comment on ke_pri above.
	Priorities []Priority `xml:"re_pri"`
}

type Priority string

const (
	PriorityNews1 Priority = "news1"
	PriorityNews2 Priority = "news2"
	PriorityIchi1 Priority = "ichi1"
	PriorityIchi2 Priority = "ichi2"
	PrioritySpec1 Priority = "spec1"
	PrioritySpec2 Priority = "spec2"
	PriorityGai1  Priority = "gai1"
	PriorityGai2  Priority = "gai2"
)

func (p Priority) NFRank() (int, bool) {
	if after, ok := strings.CutPrefix(string(p), "nf"); ok {
		number, err := strconv.Atoi(after)
		if err == nil {
			return number, true
		}
	}
	return 0, false
}

type FlagElement bool

func (f *FlagElement) UnmarshalXML(
	d *xml.Decoder, start xml.StartElement,
) error {
	*f = true
	return d.Skip()
}

type ReadingInfo string

const (
	// gikun (meaning as reading) or jukujikun (special kanji reading)
	ReadingInfoGikun ReadingInfo = "gikun"
	// word containing irregular kana usage
	ReadingInfoIrregularKana ReadingInfo = "ik"
	// out-dated or obsolete kana usage
	ReadingInfoOutdatedKana ReadingInfo = "ok"
	// rarely used kana form
	ReadingInfoRare ReadingInfo = "rk"
	// search-only kana form
	ReadingInfoSearchOnly ReadingInfo = "sk"
)

// This element records the information about the source language(s) of a
// loan-word/gairaigo. If the source language is other than English, the
// language is indicated by the xml:lang attribute. The element value (if any)
// is the source word or phrase.
type LoanSource struct {
	// The xml:lang attribute defines the language(s) from which a loanword is
	// drawn. It will be coded using the three-letter language code from the
	// ISO 639-2 standard. When absent, the value "eng" (i.e. English) is the
	// default value. The bibliographic (B) codes are used.
	Lang string `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`

	// The ls_type attribute indicates whether the lsource element fully or
	// partially describes the source word or phrase of the loanword. If
	// absent, it will have the implied value of "full". Otherwise it will
	// contain "part".
	Type LoanSourceType `xml:"ls_type,attr"`

	// The ls_wasei attribute indicates that the Japanese word has been
	// constructed from words in the source language, and not from an actual
	// phrase in that language. Most commonly used to indicate "waseieigo".
	Wasei YesNo `xml:"ls_wasei,attr"`

	Text string `xml:",chardata"`
}

func (ls *LoanSource) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	*ls = LoanSource{Lang: "eng", Type: LoadSourceTypeFull}
	type raw LoanSource
	return d.DecodeElement((*raw)(ls), &start)
}

type LoanSourceType string

const (
	LoadSourceTypeFull LoanSourceType = "full"
	LoanSourceTypePart LoanSourceType = "part"
)

type YesNo bool

func (yn *YesNo) UnmarshalText(text []byte) error {
	switch string(text) {
	case "y":
		*yn = true
	case "n":
		*yn = false
	default:
		return fmt.Errorf("cannot convert %q to jmdict.YesNo", text)
	}
	return nil
}

// Information about the lexical item as a whole.
type EntryInfo struct {
	// Type of information in <info>.
	Type InfoType `xml:"inf_type,attr"`

	Text string `xml:",chardata"`
}

type InfoType string

const (
	InfoTypeNote InfoType = "note"
)

// The sense element will record the translational equivalent of the Japanese
// word, plus other related information. Where there are several distinctly
// different meanings of the word, multiple sense elements will be employed.
type Sense struct {
	// These elements, if present, indicate that the sense is restricted to the
	// lexeme represented by the keb and/or reb.
	RestrictedToKanji    []string `xml:"stagk"`
	RestrictedToReadings []string `xml:"stagr"`

	PartsOfSpeech []string `xml:"pos"`

	Xrefs []Xref `xml:"xref"`

	// Information about the field of application of the entry/sense. When
	// absent, general application is implied. Entity coding for specific
	// fields of application.
	Fields []string `xml:"field"`

	// This element is used for other relevant information about the
	// entry/sense.
	Misc []string `xml:"misc"`

	// The sense-information elements provided for additional information to be
	// recorded about a sense. Typical usage would be to indicate such things
	// as level of currency of a sense, the regional variations, etc.
	Info []string `xml:"s_inf"`

	// For words specifically associated with regional dialects in Japanese,
	// the entity code for that dialect, e.g. ksb for Kansaiben.
	Dialects []string  `xml:"dial"`
	Glosses  []Gloss   `xml:"gloss"`
	Examples []Example `xml:"example"`
}

// This element is used to indicate a cross-reference to another entry with a
// similar or related meaning or sense. The content of this element is
// typically a keb or reb element in another entry and is intended for
// presentation; the similar values in the xk and xr attributes is intended to
// be more programmatically accessible.
type Xref struct {
	// The type of cross-reference. For example, "see": a general
	// cross-reference; "ant": antonym; "syn": synonym.
	Type XrefType `xml:"type,attr"`

	// The name of the dictionary containing the referenced entry when
	// different than that of the referencing entry.
	Dictionary string `xml:"dict,attr"`

	// The sequence number of the referenced entry.
	TargetEntryNumber int `xml:"seq,attr"`

	// The sense number of the referenced entry when only a particular sense is
	// relevant. If not present, the entire referenced entry is the subject of
	// the cross-reference.
	TargetSenseNumber *int `xml:"sno,attr"`

	// A keb element of the referenced entry.
	TargetKanji string `xml:"xk,attr"`

	// A reb element of the referenced entry.
	TargetReading string `xml:"xr,attr"`

	Text string `xml:",chardata"`
}

type XrefType string

const (
	XrefTypeAnt XrefType = "ant"
	XrefTypeSee XrefType = "see"
	XrefTypeSyn XrefType = "syn"
)

// Within each sense will be one or more "glosses", i.e. target-language words
// or phrases which are equivalents to the Japanese word. This element would
// normally be present, however it may be omitted in entries which are purely
// for a cross-reference.
type Gloss struct {
	// The xml:lang attribute defines the target language of the gloss. It will
	// be coded using the three-letter language code from the ISO 639 standard.
	// When absent, the value "eng" (i.e. English) is the default value.
	Lang string `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`

	// The g_type attribute specifies that the gloss is of a particular
	// type, e.g. "lit" (literal), "fig" (figurative), "expl" (explanation).
	Type GlossType `xml:"g_type,attr"`

	Text string `xml:",chardata"`
}

func (g *Gloss) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	*g = Gloss{Lang: "eng"}
	type raw Gloss
	return d.DecodeElement((*raw)(g), &start)
}

type GlossType string

// Several predefined values used in [Gloss.GType]. This list should not be
// considered extensive, the dictionary may define new values.
const (
	GlossTypeExplanation GlossType = "expl"
	GlossTypeFigurative  GlossType = "fig"
	GlossTypeLiteral     GlossType = "lit"
	GlossTypeTm          GlossType = "tm"
)

// The example elements contain a Japanese sentence using the term associated
// with the entry, and one or more translations of that sentence. Within the
// element, the ex_srce element will indicate the source of the sentences
// (typically the sequence number in the Tatoeba Project), the ex_text element
// will contain the form of the term in the Japanese sentence, and the ex_sent
// elements contain the example sentences.
type Example struct {
	Source    ExampleSource     `xml:"ex_srce"`
	Term      string            `xml:"ex_text"`
	Sentences []ExampleSentence `xml:"ex_sent"`
}

type ExampleSource struct {
	Type string `xml:"exsrc_type,attr"`
	Text string `xml:",chardata"`
}

type ExampleSentence struct {
	Lang string `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`
	Text string `xml:",chardata"`
}

func (es *ExampleSentence) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	*es = ExampleSentence{Lang: "eng"}
	type raw ExampleSentence
	return d.DecodeElement((*raw)(es), &start)
}
