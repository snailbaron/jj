package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/snailbaron/jj/internal/jmnedict"
)

func printEntry(e *jmnedict.Entry) {
	fmt.Printf("%d\n", e.EntSeq)

	for _, ke := range e.KanjiElements {
		fmt.Printf("    kanji: %s\n", ke.Text)
		for _, info := range ke.Info {
			fmt.Printf("        %s\n", info)
		}
		if len(ke.Priorities) > 0 {
			fmt.Printf("        priorities: %s\n",
				strings.Join(ke.Priorities, ", "))
		}
	}

	for _, re := range e.ReadingElements {
		fmt.Printf("    reading: %s\n", re.Text)
		for _, info := range re.Info {
			fmt.Printf("    %s\n", info)
		}
		if len(re.RestrictedToKanji) > 0 {
			fmt.Printf("        restricted to: %s\n",
				strings.Join(re.RestrictedToKanji, ", "))
		}
		if len(re.Priorities) > 0 {
			fmt.Printf("        priorities: %s\n",
				strings.Join(re.Priorities, ", "))
		}
	}

	for _, el := range e.TranslationElements {
		fmt.Printf("    translations:")
		for i, tr := range el.Translations {
			if i > 0 {
				fmt.Printf(",")
			}
			fmt.Printf(" %s (%s)", tr.Text, tr.Lang)
		}
		fmt.Printf("\n")

		if len(el.NameTypes) > 0 {
			fmt.Printf("        name types: %s\n",
				strings.Join(el.NameTypes, ", "))
		}

		if len(el.Xrefs) > 0 {
			fmt.Printf("        xrefs: %s\n",
				strings.Join(el.Xrefs, ", "))
		}
	}

	fmt.Printf("\n")
}

func main() {
	flag.Usage = func() {
		pr := func(format string, a ...any) {
			fmt.Fprintf(flag.CommandLine.Output(), format, a...)
		}
		pr("usage: jmnedict [-i file]\n\n")
		pr("options:\n")
		flag.PrintDefaults()
	}
	inputFilePath := flag.String(
		"i", "-", "path to the input file, \"-\" for stdin")
	flag.Parse()

	inputFile := os.Stdin
	if *inputFilePath != "-" {
		var err error
		inputFile, err = os.Open(*inputFilePath)
		if err != nil {
			log.Fatal(err)
		}
		defer inputFile.Close()
	}

	dic, err := jmnedict.Read(inputFile)
	if err != nil {
		log.Fatal(err)
	}

	for e := range dic.Entries() {
		printEntry(e)
	}
}
