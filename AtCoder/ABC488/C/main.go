package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
)

var sc *bufio.Scanner

func readInt() int {
	sc.Scan()
	i, _ := strconv.Atoi(sc.Text())
	return i
}

func readString() string {
	sc.Scan()
	return sc.Text()
}

func run(stdin io.Reader, out io.Writer) {
	sc = bufio.NewScanner(stdin)
	buf := make([]byte, 1<<20)
	sc.Buffer(buf, len(buf))
	sc.Split(bufio.ScanWords)

	n := readInt()
	s := readString()
	sums := make([]int, n)
	sm := 0
	for i, v := range s {
		if v == '1' {
			sm++
		}
		sums[i] = sm
	}
	ans := n
	for i := sm - 1; i < n; i++ {
		a := sums[i]
		if i >= sm {
			a -= sums[i-sm]
		}
		if ans > sm-a {
			ans = sm - a
		}
	}

	fmt.Fprint(out, ans)
}

func main() {
	run(os.Stdin, os.Stdout)
}
