package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"
)

func findLingestPrefix(lines []string, aligner string) int {
	lenOfLongestPrefix := -1
	for _, line := range lines {
		idx := strings.Index(line, aligner)
		if idx >= 0 {
			lenOfLongestPrefix = max(lenOfLongestPrefix, idx)
		}
	}
	return lenOfLongestPrefix
}

func align(lines []string, aligner string, fill string) []string {
	prefixLen := findLingestPrefix(lines, aligner)
	if prefixLen == -1 {
		return lines
	}

	result := make([]string, 0, len(lines))
	for _, line := range lines {
		before, after, found := strings.Cut(line, aligner)
		if found {
			fillLen := (prefixLen - len(before)) / len(fill)
			newLine := before + strings.Repeat(fill, fillLen) + aligner + after
			result = append(result, newLine)
		} else {
			result = append(result, line)
		}
	}
	return result
}

func readlines(r io.Reader) []string {
	var lines []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines
}

func main() {
	var aligner string
	var outputFilename string
	var fillString string
	flag.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: %s [OPTIONS] aligner [FILES]\n", os.Args[0])
		fmt.Fprintf(os.Stderr, "Util that align lines by specified string\n")
		fmt.Fprintf(os.Stderr, "Read lines from stdin if files not provided\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		flag.PrintDefaults()
	}
	flag.StringVar(&outputFilename, "o", "", "output file (use stdout if not specified)")
	flag.StringVar(&fillString, "fill", " ", "fill string")
	flag.Parse()

	if flag.NArg() < 1 {
		fmt.Fprintf(os.Stderr, "align string must be provided\n")
		return
	}
	aligner = flag.Arg(0)

	var lines []string
	if flag.NArg() == 1 {
		lines = readlines(os.Stdin)
	} else {
		for _, filename := range flag.Args()[1:] {
			f, err := os.Open(filename)
			if err != nil {
				fmt.Fprintf(os.Stderr, "failed to open file %s: %v\n", filename, err)
				return
			}
			lines = append(lines, readlines(f)...)
			f.Close()
		}
	}

	var out io.Writer
	var err error
	aligned := align(lines, aligner, fillString)
	if outputFilename != "" {
		out, err = os.Create(outputFilename)
		if err != nil {
			fmt.Fprintf(os.Stderr, "failed to create file %s: %v\n", outputFilename, err)
			return
		}
	} else {
		out = os.Stdout
	}
	for _, line := range aligned {
		fmt.Fprintln(out, line)
	}
}
