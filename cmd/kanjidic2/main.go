package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/snailbaron/jj/internal/kanjidic2"
)

func printCharacter(c *kanjidic2.Character) {
	fmt.Printf("%s\n", c.Literal)

	if len(c.Codepoints) > 0 {
		fmt.Printf("    codepoints:")
		for _, cp := range c.Codepoints {
			fmt.Printf(" %s:%s", cp.CPType, cp.Value)
		}
		fmt.Printf("\n")
	}

	if len(c.Radicals) > 0 {
		fmt.Printf("    radicals:")
		for _, rad := range c.Radicals {
			fmt.Printf(" %s:%d", rad.RadType, rad.Number)
		}
		fmt.Printf("\n")
	}

	if c.Grade > 0 {
		fmt.Printf("    grade: %v\n", c.Grade)
	}

	if len(c.StrokeCounts) > 0 {
		fmt.Printf("    stroke count: %d", c.StrokeCounts[0])
		if len(c.StrokeCounts) > 1 {
			fmt.Printf(" (")
			for i, count := range c.StrokeCounts[1:] {
				if i > 0 {
					fmt.Printf(", ")
				}
				fmt.Printf("%d", count)
			}
		}
		fmt.Printf("\n")
	}

	if len(c.Variants) > 0 {
		fmt.Printf("    variants:")
		for _, v := range c.Variants {
			fmt.Printf(" %s:%s", v.VarType, v.Value)
		}
		fmt.Printf("\n")
	}

	if c.Freq > 0 {
		fmt.Printf("    frequency: %d\n", c.Freq)
	}

	if len(c.RadNames) > 0 {
		fmt.Printf("    radical names:")
		for _, name := range c.RadNames {
			fmt.Printf(" %s", name)
		}
		fmt.Printf("\n")
	}

	if c.JLPT > 0 {
		fmt.Printf("    JLPT: %d\n", c.JLPT)
	}

	if len(c.DicRefs) > 0 {
		fmt.Printf("    dictionary references:")
		for _, ref := range c.DicRefs {
			fmt.Printf(" (%s", ref.Type)
			if ref.MVol > 0 {
				fmt.Printf(" vol %d", ref.MVol)
			}
			if ref.MPage > 0 {
				fmt.Printf(" page %d", ref.MPage)
			}
			fmt.Printf(" %s)", ref.IndexNumber)
		}
		fmt.Printf("\n")
	}

	if len(c.QueryCodes) > 0 {
		fmt.Printf("    query codes:")
		for _, code := range c.QueryCodes {
			fmt.Printf(" (%s", code.Type)
			if code.SkipMisclass != "" {
				fmt.Printf(" misclass %s", code.SkipMisclass)
			}
			fmt.Printf(" %s)", code.Value)
		}
		fmt.Printf("\n")
	}

	for _, rm := range c.ReadingMeaningGroups {
		fmt.Printf("    ")
		for _, read := range rm.Readings {
			fmt.Printf("(%s:%s", read.RType, read.OnType)
			if read.ApprovedForJouyou {
				fmt.Printf(" JY")
			}
			fmt.Printf(") %s", read.Text)
		}
		fmt.Printf(" :")
		for _, mean := range rm.Meanings {
			fmt.Printf(" %s:%s", mean.Lang, mean.Text)
		}
		fmt.Printf("\n")
	}

	fmt.Printf("\n")
}

func main() {
	flag.Usage = func() {
		fmt.Fprintf(flag.CommandLine.Output(),
			`usage: kanjidic2 -i file

options:
`)
		flag.PrintDefaults()
	}
	inputFilePath := flag.String("i", "", "path to input `file`")
	flag.Parse()

	if *inputFilePath == "" {
		flag.Usage()
		os.Exit(2)
	}

	dic, err := kanjidic2.Open(*inputFilePath)
	if err != nil {
		log.Fatal(err)
	}
	defer dic.Close()

	for e := range dic.Entries() {
		printCharacter(e)
	}
	if err := dic.Err(); err != nil {
		log.Fatal(err)
	}
}
