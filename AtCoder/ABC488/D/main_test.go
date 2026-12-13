package main

import (
	"bytes"
	"io"
	"strings"
	"testing"
)

func Test_run(t *testing.T) {
	type args struct {
		stdin io.Reader
	}
	tests := []struct {
		name    string
		args    args
		wantOut string
	}{
		{name: "1", args: args{stdin: strings.NewReader(`6
4 5 4 1 2 3`)}, wantOut: `2`},
		{name: "2", args: args{stdin: strings.NewReader(`10
3 1 4 1 5 9 2 6 5 3`)}, wantOut: `9`},
		{name: "3", args: args{stdin: strings.NewReader(`15
13 10 9 12 15 10 3 15 12 6 14 2 3 13 3`)}, wantOut: `49`},
		{name: "chain", args: args{stdin: strings.NewReader(`5
2 3 4 5 5`)}, wantOut: `10`},
		{name: "separate components", args: args{stdin: strings.NewReader(`6
1 1 3 3 5 5`)}, wantOut: `3`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out := &bytes.Buffer{}
			run(tt.args.stdin, out)
			if gotOut := out.String(); gotOut != tt.wantOut {
				t.Errorf("run() = %v, want %v", gotOut, tt.wantOut)
			}
		})
	}
}
