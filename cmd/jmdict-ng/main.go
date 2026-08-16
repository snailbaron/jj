package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/snailbaron/jj/internal/jmdict"
)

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

	log.Println("JMdict created at:", jmd.Created)
	log.Println("JMdict version:", jmd.Version)

	fmt.Printf("entities:\n")
	for k, v := range jmd.Entities {
		fmt.Printf("  %s → %q\n", k, v)
	}

	for i, entry := range jmd.EnumerateEntries() {
		fmt.Printf("got entry: %+v\n", entry)
		if i >= 3 {
			break
		}
	}

	if err := jmd.Err(); err != nil {
		log.Fatal(err)
	}
	log.Println("success")
}
