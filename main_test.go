package main

import (
	"strings"
	"testing"
)

func produceAlign(input, aligner, fillString string) string {
	lines := strings.Split(input, "\n")
	lines = align(lines, aligner, fillString)
	return strings.Join(lines, "\n")
}

func TestAlignSimple(t *testing.T) {
	const aligner = "="
	const fillString = " "
	const input = `
a = 1
ab = 2
abc = 3
`
	const output = `
a   = 1
ab  = 2
abc = 3
`
	res := produceAlign(input, aligner, fillString)
	if res != output {
		t.Errorf("failed\nexpected: %s\ngot: %s\n", output, res)
	}
}

func TestAlignFillString(t *testing.T) {
	const aligner = "="
	const fillString = "!"
	const input = `
a = 1
ab = 2
abc = 3
`
	const output = `
a !!= 1
ab != 2
abc = 3
`
	res := produceAlign(input, aligner, fillString)
	if res != output {
		t.Errorf("failed\nexpected: %s\ngot: %s\n", output, res)
	}
}

func TestAlignNonExistingAligner(t *testing.T) {
	const aligner = "?"
	const fillString = " "
	const input = `
a = 1
ab = 2
abc = 3
`
	const output = `
a = 1
ab = 2
abc = 3
`
	res := produceAlign(input, aligner, fillString)
	if res != output {
		t.Errorf("failed\nexpected: %s\ngot: %s\n", output, res)
	}
}

