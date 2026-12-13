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

func run(stdin io.Reader, out io.Writer) {
	sc = bufio.NewScanner(stdin)
	buf := make([]byte, 1<<20)
	sc.Buffer(buf, len(buf))
	sc.Split(bufio.ScanWords)

	n := readInt()
	next := make([]int, n)
	for i := 0; i < n; i++ {
		next[i] = readInt() - 1
	}

	dp := make([][]int, 21)
	dp[0] = next
	for i := 1; i <= 20; i++ {
		dp[i] = make([]int, n)
		for j := 0; j < n; j++ {
			dp[i][j] = dp[i-1][dp[i-1][j]]
		}
	}

	cnt := make([]int, n)
	for i := 0; i < n; i++ {
		cnt[dp[20][i]]++
	}

	ans := 0
	for _, v := range cnt {
		ans += v * (v - 1) / 2
	}

	fmt.Fprint(out, ans)
}

func main() {
	run(os.Stdin, os.Stdout)
}
