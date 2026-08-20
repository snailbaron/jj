package main

import (
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"slices"
	"strings"

	"github.com/snailbaron/jj/internal/jmdict"
)

func join[T ~string](xs []T) string {
	b := strings.Builder{}
	for i, x := range xs {
		if i > 0 {
			b.WriteString(", ")
		}
		fmt.Fprintf(&b, "%s", x)
	}
	return b.String()
}

func printEntry(w io.Writer, entry *jmdict.Entry) {
	pr := func(format string, a ...any) {
		fmt.Fprintf(w, format, a...)
	}

	pr("%d\n", entry.Number)
	if len(entry.KanjiElements) > 0 {
		pr("Kanji\n")
		for _, ke := range entry.KanjiElements {
			pr("  %s", ke.Text)
			if len(ke.Info) > 0 {
				pr(" (%s)", join(ke.Info))
			}
			if len(ke.Priorities) > 0 {
				pr(" (%s)", join(ke.Priorities))
			}
			pr("\n")
		}
	}

	if len(entry.ReadingElements) > 0 {
		pr("Reading\n")
		for _, re := range entry.ReadingElements {
			pr("  %s", re.Text)
			if re.NoKanji {
				pr(" nokanji")
			}
			if len(re.RestrictedToKanji) > 0 {
				pr(" (only %s)", join(re.RestrictedToKanji))
			}
			if len(re.Info) > 0 {
				pr(" (%s)", join(re.Info))
			}
			if len(re.Priorities) > 0 {
				pr(" (%s)", join(re.Priorities))
			}
			pr("\n")
		}
	}

	if len(entry.LoanSources) > 0 {
		pr("Loan\n")
		for _, l := range entry.LoanSources {
			pr("%s %s %s", l.Text, l.Lang, l.Type)
			if l.Wasei {
				pr(" wasei")
			}
			pr("\n")
		}
	}

	for _, info := range entry.Info {
		pr("%s: %s\n", info.Type, info.Text)
	}

	for i, sense := range entry.Senses {
		pr("%d:\n", i+1)
		restrictedTo := slices.Concat(
			sense.RestrictedToKanji, sense.RestrictedToReadings)
		if len(restrictedTo) > 0 {
			pr("  (only %s)\n", join(restrictedTo))
		}
		pr("  %s\n", join(sense.PartsOfSpeech))
		if len(sense.Xrefs) > 0 {
			pr("  (")
			for _, xref := range sense.Xrefs {
				pr(" %v", xref)
			}
			pr(")\n")
		}
		if len(sense.Fields) > 0 {
			pr("  (fields: %s)\n", join(sense.Fields))
		}
		for _, misc := range sense.Misc {
			pr("  misc: %s\n", misc)
		}
		for _, info := range sense.Info {
			pr("  info: %s\n", info)
		}
		if len(sense.Dialects) > 0 {
			pr("  dialect: %s\n", join(sense.Dialects))
		}
		for _, gloss := range sense.Glosses {
			pr("  (%s) %s: %s\n", gloss.Lang, gloss.Type, gloss.Text)
		}
		if len(sense.Examples) > 0 {
			for _, ex := range sense.Examples {
				pr("  (%s %s) %s\n", ex.Source.Type, ex.Source.Text, ex.Term)
				for _, sent := range ex.Sentences {
					pr("    (%s) %s\n", sent.Lang, sent.Text)
				}
			}
		}
	}
}

func main() {
	inputFilePath := flag.String("i", "-", "path to input `file`, '-' for stdin")
	flag.Parse()

	inputFile := os.Stdin
	if *inputFilePath != "-" {
		var err error
		inputFile, err = os.Open(*inputFilePath)
		if err != nil {
			log.Fatal(err)
		}
		defer func() {
			if err := inputFile.Close(); err != nil {
				log.Print(err)
			}
		}()
	}

	jmd, err := jmdict.Read(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	if flag.NArg() != 1 {
		flag.Usage()
		os.Exit(1)
	}
	word := flag.Arg(0)
	_ = word

	fmt.Printf("JMdict %s (%s)\n", jmd.Version, jmd.Created.Format("2006 Jan 02"))

	for entry := range jmd.Entries() {
		found := false
		for _, ke := range entry.KanjiElements {
			if ke.Text == word {
				found = true
			}
		}
		for _, re := range entry.ReadingElements {
			if re.Text == word {
				found = true
			}
		}

		if found {
			printEntry(os.Stdout, entry)
		}
	}

	if err := jmd.Err(); err != nil {
		log.Fatal(err)
	}
}
