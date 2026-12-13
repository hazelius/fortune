package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

var sc *bufio.Scanner

func readString() string {
	sc.Scan()
	return sc.Text()
}

func run(stdin io.Reader, out io.Writer) {
	sc = bufio.NewScanner(stdin)
	sc.Split(bufio.ScanWords)

	s, t, u := readString(), readString(), readString()
	if !strings.Contains(s, u[:1]) {
		fmt.Fprint(out, "No")
		return
	}
	if !strings.Contains(t, u[1:]) {
		fmt.Fprint(out, "No")
		return
	}

	fmt.Fprint(out, "Yes")
}

func main() {
	run(os.Stdin, os.Stdout)
}
