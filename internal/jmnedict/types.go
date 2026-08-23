package jmnedict

import "encoding/xml"

// Entries consist of kanji elements, reading elements name translation
// elements. Each entry must have at least one reading element and one sense
// element. Others are optional.
type Entry struct {
	// A unique numeric sequence number for each entry.
	EntSeq int `xml:"ent_seq"`

	KanjiElements       []KanjiElement       `xml:"k_ele"`
	ReadingElements     []ReadingElement     `xml:"r_ele"`
	TranslationElements []TranslationElement `xml:"trans"`
}

// The kanji element, or in its absence, the reading element, is the defining
// component of each entry. The overwhelming majority of entries will have a
// single kanji element associated with an entity name in Japanese. Where there
// are multiple kanji elements within an entry, they will be orthographical
// variants of the same word, either using variations in okurigana, or
// alternative and equivalent kanji. Common "mis-spellings" may be included,
// provided they are associated with appropriate information fields. Synonyms
// are not included; they may be indicated in the cross-reference field
// associated with the sense element.
type KanjiElement struct {
	// This element will contain an entity name in Japanese which is written
	// using at least one non-kana character (usually kanji, but can be other
	// characters). The valid characters are kanji, kana, related characters
	// such as chouon and kurikaeshi, and in exceptional cases, letters from
	// other alphabets.
	Text string `xml:"keb"`

	// This is a coded information field related specifically to the
	// orthography of the keb, and will typically indicate some unusual aspect,
	// such as okurigana irregularity.
	Info []string `xml:"ke_inf"`

	// This and the equivalent re_pri field are provided to record information
	// about the relative priority of the entry, and are for use either by
	// applications which want to concentrate on entries of a particular
	// priority, or to generate subset files. The reason both the kanji and
	// reading elements are tagged is because on occasions a priority is only
	// associated with a particular kanji/reading pair.
	Priorities []string `xml:"ke_pri"`
}

// The reading element typically contains the valid readings of the word(s) in
// the kanji element using modern kanadzukai. Where there are multiple reading
// elements, they will typically be alternative readings of the kanji element.
// In the absence of a kanji element, i.e. in the case of a word or phrase
// written entirely in kana, these elements will define the entry.
type ReadingElement struct {
	// This element content is restricted to kana and related characters such
	// as chouon and kurikaeshi. Kana usage will be consistent between the keb
	// and reb elements; e.g. if the keb contains katakana, so too will the
	// reb.
	Text string `xml:"reb"`

	// This element is used to indicate when the reading only applies to a
	// subset of the keb elements in the entry. In its absence, all readings
	// apply to all kanji elements. The contents of this element must exactly
	// match those of one of the keb elements.
	RestrictedToKanji []string `xml:"re_restr"`

	// General coded information pertaining to the specific reading. Typically
	// it will be used to indicate some unusual aspect of the reading.
	Info []string `xml:"re_inf"`

	// See the comment on ke_pri above.
	Priorities []string `xml:"re_pri"`
}

// The trans element will record the translational equivalent of the Japanese
// name, plus other related information.
type TranslationElement struct {
	// The type of name, recorded in the appropriate entity codes.
	NameTypes []string `xml:"name_type"`

	// This element is used to indicate a cross-reference to another entry with
	// a similar or related meaning or sense. The content of this element is
	// typically a keb or reb element in another entry. In some cases a keb
	// will be followed by a reb and/or a sense number to provide a precise
	// target for the cross-reference. Where this happens, a JIS "centre-dot"
	// (0x2126) is placed between the components of the cross-reference.
	Xrefs []string `xml:"xref"`

	Translations []Translation `xml:"trans_det"`
}

// The actual translations of the name, usually as a transcription into the
// target language.
type Translation struct {
	// The xml:lang attribute defines the target language of the translated
	// name. It will be coded using the three-letter language code from the ISO
	// 639-2 standard. When absent, the value "eng" (i.e. English) is the
	// default value. The bibliographic (B) codes are used.
	Lang string `xml:"http://www.w3.org/XML/1998/namespace lang,attr"`

	Text string `xml:",chardata"`
}

func (t *Translation) UnmarshalXML(d *xml.Decoder, start xml.StartElement) error {
	type raw Translation
	*t = Translation{Lang: "eng"}
	return d.DecodeElement((*raw)(t), &start)
}
