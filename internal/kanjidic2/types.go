package kanjidic2

import (
	"encoding/xml"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type Number int

func (n *Number) UnmarshalText(text []byte) (err error) {
	*(*int)(n), err = strconv.Atoi(string(text))
	return err
}

// Header contains identification information about the version of the file.
type Header struct {
	XMLName string `xml:"header"`

	// FileVersion denotes the version of kanjidic2 structure, as more than one
	// version may exist.
	FileVersion int `xml:"file_version"`

	// DatabaseVersion is the version of the file.
	DatabaseVersion DatabaseVersion `xml:"database_version"`

	// The date the file was created.
	DateOfCreation Date `xml:"date_of_creation"`
}

// DatabaseVersion holds a version stored in XML in the format YYYY-NN where NN
// is a number starting with 01 for the first version released in a calendar
// year, then increasing for each version in that year.
type DatabaseVersion struct {
	Year   int
	Number int
}

func (v *DatabaseVersion) UnmarshalText(text []byte) error {
	err := fmt.Errorf(
		"expected database version in YYYY-NN format, got %q", text)

	parts := strings.SplitN(string(text), "-", 2)
	if len(parts) != 2 {
		return err
	}

	year, yearErr := strconv.Atoi(parts[0])
	number, numberErr := strconv.Atoi(parts[1])
	if yearErr != nil || numberErr != nil {
		return err
	}

	*v = DatabaseVersion{Year: year, Number: number}
	return nil
}

// Date holds a date stored in XML in international format (YYYY-MM-DD).
type Date time.Time

func (d *Date) UnmarshalText(text []byte) (err error) {
	*(*time.Time)(d), err = time.Parse("2006-01-02", string(text))
	return err
}

type Character struct {
	XMLName string `xml:"character"`

	// The character itself in UTF8 coding.
	Literal string `xml:"literal"`

	// The codepoint element states the code of the character in the various
	// character set standards.
	Codepoints []CPValue `xml:"codepoint>cp_value"`

	Radicals []RadValue `xml:"radical>rad_value"`

	// The kanji grade level. 1 through 6 indicates a Kyouiku kanji and the
	// grade in which the kanji is taught in Japanese schools. 8 indicates it
	// is one of the remaining Jouyou Kanji to be learned in junior high
	// school. 9 indicates it is a Jinmeiyou (for use in names) kanji which in
	// addition to the Jouyou kanji are approved for use in family name
	// registers and other official documents. 10 also indicates a Jinmeiyou
	// kanji which is a variant of a Jouyou kanji. [G]
	Grade Grade `xml:"misc>grade"`

	// The stroke count of the kanji, including the radical. If more than one,
	// the first is considered the accepted count, while subsequent ones are
	// common miscounts. (See Appendix E. of the KANJIDIC documentation for
	// some of the rules applied when counting strokes in some of the
	// radicals.) [S]
	StrokeCounts []int `xml:"misc>stroke_count"`

	// Either a cross-reference code to another kanji, usually regarded as a
	// variant, or an alternative indexing code for the current kanji. The type
	// of variant is given in the var_type attribute.
	Variants []Variant `xml:"misc>variant"`

	// A frequency-of-use ranking. The 2,500 most-used characters have a
	// ranking; those characters that lack this field are not ranked. The
	// frequency is a number from 1 to 2,500 that expresses the relative
	// frequency of occurrence of a character in modern Japanese. This is based
	// on a survey in newspapers, so it is biassed towards kanji used in
	// newspaper articles. The discrimination between the less frequently used
	// kanji is not strong. (Actually there are 2,501 kanji ranked as there was
	// a tie.)
	Freq int `xml:"misc>freq"`

	// When the kanji is itself a radical and has a name, this element contains
	// the name (in hiragana.) [T2]
	RadNames []string `xml:"misc>rad_name"`

	// The (former) Japanese Language Proficiency test level for this kanji.
	// Values range from 1 (most advanced) to 4 (most elementary). This field
	// does not appear for kanji that were not required for any JLPT level.
	// Note that the JLPT test levels changed in 2010, with a new 5-level
	// system (N1 to N5) being introduced. No official kanji lists are
	// available for the new levels. The new levels are regarded as being
	// similar to the old levels except that the old level 2 is now divided
	// between N2 and N3.
	JLPT int `xml:"misc>jlpt"`

	// This element contains the index numbers and similar unstructured
	// information such as page numbers in a number of published dictionaries,
	// and instructional books on kanji.
	DicRefs []DicRef `xml:"dic_number>dic_ref"`

	// These codes contain information relating to the glyph, and can be used
	// for finding a required kanji. The type of code is defined by the qc_type
	// attribute.
	QueryCodes []QCode `xml:"query_code>q_code"`

	ReadingMeaningGroups []RMGroup `xml:"reading_meaning>rmgroup"`

	// Japanese readings that are now only associated with names.
	Nanoris []string `xml:"reading_meaning>nanori"`
}

// The cp_value contains the codepoint of the character in a particular
// standard. The standard will be identified in the cp_type attribute.
type CPValue struct {
	CPType CPType `xml:"cp_type,attr"`
	Value  string `xml:",chardata"`
}

// CPType states the coding standard applying to the element.
type CPType string

const (
	// JIS X 0208-1997 - kuten coding (p-nn-nn)
	CPTypeJIS208 CPType = "jis208"
	// JIS X 0212-1990 - kuten coding (p-nn-nn)
	CPTypeJIS212 CPType = "jis212"
	// JIS X 0213-2000 - kuten coding (p-nn-nn)
	CPTypeJIS213 CPType = "jis213"
	// Unicode 4.0 - hex coding (4 or 5 hexadecimal digits)
	CPTypeUCS CPType = "ucs"
)

// The radical number, in the range 1 to 214. The particular classification
// type is stated in the rad_type attribute.
type RadValue struct {
	// The rad_type attribute states the type of radical classification.
	// 	- classical - based on the system first used in the KangXi Zidian. The
	// 	  Shibano "JIS Kanwa Jiten" is used as the reference source.
	// 	- nelson_c - as used in the Nelson "Modern Japanese-English
	// 	- Character Dictionary" (i.e. the Classic, not the New Nelson).
	// 	- This will only be used where Nelson reclassified the kanji.
	RadType RadType `xml:"rad_type,attr"`

	Number Number `xml:",chardata"`
}

type RadType string

const (
	// Based on the system first used in the KangXi Zidian. The Shibano "JIS
	// Kanwa Jiten" is used as the reference source.
	RadTypeClassical RadType = "classical"

	// As used in the Nelson "Modern Japanese-English Character Dictionary"
	// (i.e. the Classic, not the New Nelson). This will only be used where
	// Nelson reclassified the kanji.
	RadTypeNelsonC RadType = "nelson_c"
)

// Grade is the kanji grade level. 1 through 6 indicates a Kyouiku kanji and
// the grade in which the kanji is taught in Japanese schools. 8 indicates it
// is one of the remaining Jouyou Kanji to be learned in junior high school. 9
// indicates it is a Jinmeiyou (for use in names) kanji which in addition to
// the Jouyou kanji are approved for use in family name registers and other
// official documents. 10 also indicates a Jinmeiyou kanji which is a variant
// of a Jouyou kanji. [G]
type Grade int

const (
	Grade1                      Grade = 1
	Grade2                      Grade = 2
	Grade3                      Grade = 3
	Grade4                      Grade = 4
	Grade5                      Grade = 5
	Grade6                      Grade = 6
	GradeJuniorHighSchool       Grade = 8
	GradeJinmeiyou              Grade = 9
	GradeJinmeiyouJouyouVariant Grade = 10
)

func (g Grade) String() string {
	x := int(g)

	switch g {
	case GradeJuniorHighSchool:
		return "high school"
	case GradeJinmeiyou:
		return "jinmeiyou"
	case GradeJinmeiyouJouyouVariant:
		return "jinmeiyou variant"
	}

	if g >= 1 && g <= 6 {
		return fmt.Sprintf("grade %d", x)
	}

	return strconv.Itoa(x)
}

// Either a cross-reference code to another kanji, usually regarded as a
// variant, or an alternative indexing code for the current kanji. The type of
// variant is given in the var_type attribute.
type Variant struct {
	// The var_type attribute indicates the type of variant code. The current
	// values are:
	// 	- jis208 - in JIS X 0208 - kuten coding
	// 	- jis212 - in JIS X 0212 - kuten coding
	// 	- jis213 - in JIS X 0213 - kuten coding
	// (most of the above relate to "shinjitai/kyuujitai" alternative character
	// glyphs)
	// 	- deroo - De Roo number - numeric
	// 	- njecd - Halpern NJECD index number - numeric
	// 	- s_h - The Kanji Dictionary (Spahn & Hadamitzky) - descriptor
	// 	- nelson_c - "Classic" Nelson - numeric
	// 	- oneill - Japanese Names (O'Neill) - numeric
	// 	- ucs - Unicode codepoint- hex
	VarType VarType `xml:"var_type,attr"`

	Value string `xml:",chardata"`
}

type VarType string

const (
	// in JIS X 0208 - kuten coding
	VarTypeJIS208 VarType = "jis208"
	// in JIS X 0212 - kuten coding
	VarTypeJIS212 VarType = "jis212"
	// in JIS X 0213 - kuten coding
	VarTypeJIS213 VarType = "jis213"
	// De Roo number - numeric
	VarTypeDeRoo VarType = "deroo"
	// Halpern NJECD index number - numeric
	VarTypeNJECD VarType = "njecd"
	// The Kanji Dictionary (Spahn & Hadamitzky) - descriptor
	VarTypeSpahnHadamitzky VarType = "s_h"
	// "Classic" Nelson - numeric
	VarTypeClassicNelson VarType = "nelson_c"
	// Japanese Names (O'Neill) - numeric
	VarTypeONeill VarType = "oneill"
	// Unicode codepoint- hex
	VarTypeUCS VarType = "ucs"
)

// Each dic_ref contains an index number. The particular dictionary, etc. is
// defined by the dr_type attribute.
type DicRef struct {
	// The dr_type defines the dictionary or reference book, etc. to which
	// dic_ref element applies.
	Type DicRefType `xml:"dr_type,attr"`

	// MVol contains the volume of the dictionary in which the kanji is found
	// when the [DicRef.Type] is [DicRefTypeMorohashi].
	MVol int `xml:"m_vol,attr"`

	// MPage contains the page number in the volume when the [DicRef.Type] is
	// [DicRefTypeMorohashi].
	MPage int `xml:"m_page,attr"`

	IndexNumber string `xml:",chardata"`
}

// DicRefType defines the dictionary or reference book, etc. to which dic_ref
// element applies.
type DicRefType string

const (
	// "Modern Reader's Japanese-English Character Dictionary", edited by
	// Andrew Nelson (now published as the "Classic" Nelson).
	DicRefTypeClassicNelson DicRefType = "nelson_c"

	// "The New Nelson Japanese-English Character Dictionary", edited by John
	// Haig.
	DicRefTypeNewNelson DicRefType = "nelson_n"

	// "New Japanese-English Character Dictionary", edited by Jack Halpern.
	DicRefTypeHalpernNJECD DicRefType = "halpern_njecd"

	// "Kodansha Kanji Dictionary", (2nd Ed. of the NJECD) edited by Jack
	// Halpern.
	DicRefTypeHalpernKodansha DicRefType = "halpern_kkd"

	// "Kanji Learners Dictionary" (Kodansha) edited by Jack Halpern.
	DicRefTypeHalpernKKLD DicRefType = "halpern_kkld"

	// "Kanji Learners Dictionary" (Kodansha), 2nd edition (2013) edited by
	// Jack Halpern.
	DicRefTypeHalpernKKLD2 DicRefType = "halpern_kkld_2ed"

	// "Remembering The Kanji" by James Heisig.
	DicRefTypeHeisig DicRefType = "heisig"

	// "Remembering The Kanji, Sixth Ed." by James Heisig.
	DicRefTypeHeisig6 DicRefType = "heisig6"

	// "A New Dictionary of Kanji Usage" (Gakken)
	DicRefTypeGakken DicRefType = "gakken"

	// "Japanese Names", by P.G. O'Neill.
	DicRefTypeONeillNames DicRefType = "oneill_names"

	// "Essential Kanji" by P.G. O'Neill.
	DicRefTypeONeillEssentialKanji DicRefType = "oneill_kk"

	// "Daikanwajiten" compiled by Morohashi. For some kanji two additional
	// attributes are used: m_vol: the volume of the dictionary in which the
	// kanji is found, and m_page: the page number in the volume.
	DicRefTypeMorohashi DicRefType = "moro"

	// "A Guide To Remembering Japanese Characters" by Kenneth G. Henshall.
	DicRefTypeHenshall DicRefType = "henshall"

	// "Kanji and Kana" by Spahn and Hadamitzky.
	DicRefTypeSpahnHadamitzky DicRefType = "sh_kk"

	// "Kanji and Kana" by Spahn and Hadamitzky (2011 edition).
	DicRefTypeSpahnHadamitzky2 DicRefType = "sh_kk2"

	// "A Guide To Reading and Writing Japanese" edited by Florence Sakade.
	DicRefTypeSakade DicRefType = "sakade"

	// Japanese Kanji Flashcards, by Max Hodges and Tomoko Okazaki. (Series
	// 1)
	DicRefTypeJapaneseKanjiFlashcards DicRefType = "jf_cards"

	// "A Guide To Reading and Writing Japanese" 3rd edition, edited by
	// Henshall, Seeley and De Groot.
	DicRefTypeHenshall3 DicRefType = "henshall3"

	// Tuttle Kanji Cards, compiled by Alexander Kask.
	DicRefTypeTuttleKanjiCards DicRefType = "tutt_cards"

	// "The Kanji Way to Japanese Language Power" by Dale Crowley.
	DicRefTypeCrowley DicRefType = "crowley"

	// "Kanji in Context" by Nishiguchi and Kono.
	DicRefTypeKanjiInContext DicRefType = "kanji_in_context"

	// "Japanese For Busy People" vols I-III, published by the AJLT. The codes
	// are the volume.chapter.
	DicRefTypeBusyPeople DicRefType = "busy_people"

	// the "Kodansha Compact Kanji Guide".
	DicRefTypeKodanshaCompact DicRefType = "kodansha_compact"

	// codes from Yves Maniette's "Les Kanjis dans la tete" French adaptation
	// of Heisig.
	DicRefTypeManiette DicRefType = "maniette"
)

// The q_code contains the actual query-code value, according to the qc_type
// attribute.
type QCode struct {
	// The qc_type attribute defines the type of query code.
	Type QCType `xml:"qc_type,attr"`

	// The values of this attribute indicate the type if misclassification.
	SkipMisclass SkipMisclass `xml:"skip_misclass,attr"`

	Value string `xml:",chardata"`
}

type QCType string

const (
	// Halpern's SKIP (System of Kanji Indexing by Patterns) code. The format
	// is n-nn-nn. See the KANJIDIC documentation for a description of the
	// code and restrictions on the commercial use of this data. [P] There
	// are also a number of misclassification codes, indicated by the
	// "skip_misclass" attribute.
	QCTypeSkip QCType = "skip"

	// the descriptor codes for The Kanji Dictionary (Tuttle 1996) by Spahn and
	// Hadamitzky. They are in the form nxnn.n, e.g. 3k11.2, where the kanji
	// has 3 strokes in the identifying radical, it is radical "k" in the SH
	// classification system, there are 11 other strokes, and it is the 2nd
	// kanji in the 3k11 sequence. (I am very grateful to Mark Spahn for
	// providing the list of these descriptor codes for the kanji in this
	// file.) [I]
	QCTypeShDesc QCType = "sh_desc"

	// the "Four Corner" code for the kanji. This is a code invented by Wang
	// Chen in 1928. See the KANJIDIC documentation for an overview of the Four
	// Corner System. [Q]
	QCTypeFourCorner QCType = "four_corner"

	// the codes developed by the late Father Joseph De Roo, and published in
	// his book "2001 Kanji" (Bonjinsha). Fr De Roo gave his permission for
	// these codes to be included. [DR]
	QCTypeDeRoo QCType = "deroo"

	// a possible misclassification of the kanji according
	// to one of the code types. (See the "Z" codes in the KANJIDIC
	// documentation for more details.)
	QCTypeMisclass QCType = "misclass"
)

// SkipMisclass indicates the type if misclassification.
type SkipMisclass string

const (
	// A mistake in the division of the kanji
	SkipMisclassPosn SkipMisclass = "posn"

	// A mistake in the number of strokes
	SkipMisclassStrokeCount SkipMisclass = "stroke_count"

	// Mistakes in both division and strokes
	SkipMisclassStrokeAndPosn SkipMisclass = "stroke_and_posn"

	// Ambiguous stroke counts depending on glyph
	SkipMisclassDiff SkipMisclass = "stroke_diff"
)

// The readings for the kanji in several languages, and the meanings, also in
// several languages. The readings and meanings are grouped to enable the
// handling of the situation where the meaning is differentiated by reading.
// [T1]
type RMGroup struct {
	Readings []Reading `xml:"reading"`
	Meanings []Meaning `xml:"meaning"`
}

// The reading element contains the reading or pronunciation of the kanji.
type Reading struct {
	// The r_type attribute defines the type of reading in the reading element.
	RType RType `xml:"r_type,attr"`

	// OnType, if present, indicates the type of on-reading. Currently not
	// used.
	OnType OnType `xml:"on_type,attr"`

	// r_status, if present, will indicate with a value of "jy" whether the
	// reading is approved for a "Jouyou kanji". (The r_status attribute is not
	// currently used.)
	ApprovedForJouyou RStatus `xml:"r_status,attr"`

	Text string `xml:",chardata"`
}

type RType string

const (
	// the modern PinYin romanization of the Chinese reading of the kanji. The
	// tones are represented by a concluding digit. [Y]
	RTypePinyin RType = "pinyin"

	// the romanized form of the Korean reading(s) of the kanji. The readings
	// are in the (Republic of Korea) Ministry of Education style of
	// romanization. [W]
	RTypeKoreanR RType = "korean_r"

	// the Korean reading(s) of the kanji in hangul.
	RTypeKoreanH RType = "korean_h"

	// the Vietnamese readings supplied by Minh Chau Pham.
	RTypeVietnam RType = "vietnam"

	// the "on" Japanese reading of the kanji, in katakana. Another attribute
	// r_status, if present, will indicate with a value of "jy" whether the
	// reading is approved for a "Jouyou kanji". (The r_status attribute is not
	// currently used.) A further attribute on_type, if present,  will indicate
	// with a value of kan, go, tou or kan'you the type of on-reading. (The
	// on_type attribute is not currently used.)
	RTypeJaOn RType = "ja_on"

	// the "kun" Japanese reading of the kanji, usually in hiragana. Where
	// relevant the okurigana is also included separated by a ".". Readings
	// associated with prefixes and suffixes are marked with a "-". A second
	// attribute r_status, if present, will indicate with a value of "jy"
	// whether the reading is approved for a "Jouyou kanji". (The r_status
	// attribute is not currently used.)
	RTypeJaKun RType = "ja_kun"
)

type OnType string

const (
	OnTypeKan    OnType = "kan"
	OnTypeGo     OnType = "go"
	OnTypeTou    OnType = "tou"
	OnTypeKanYou OnType = "kan'you"
)

type RStatus bool

func (s *RStatus) UnmarshalText(text []byte) error {
	*(*bool)(s) = string(text) == "jy"
	return nil
}

// The meaning associated with the kanji.
type Meaning struct {
	// The m_lang attribute defines the target language of the meaning. It will
	// be coded using the two-letter language code from the ISO 639-1 standard.
	// When absent, the value "en" (i.e. English) is implied. [{}]
	Lang string `xml:"m_lang,attr"`

	Text string `xml:",chardata"`
}

func (m *Meaning) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	m.Lang = "en"
	type raw Meaning
	return d.DecodeElement((*raw)(m), &start)
}
