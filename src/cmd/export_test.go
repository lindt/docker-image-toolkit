/*
Copyright © 2025 Manitaro
*/
package cmd

import (
	"reflect"
	"testing"
)

func TestSplitByDelimiter(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want [][]string
	}{
		{
			name: "single command",
			in:   []string{"echo", "hi"},
			want: [][]string{{"echo", "hi"}},
		},
		{
			name: "two commands",
			in:   []string{"./a", "--", "./b", "c"},
			want: [][]string{{"./a"}, {"./b", "c"}},
		},
		{
			name: "trailing delimiter",
			in:   []string{"./a", "--"},
			want: [][]string{{"./a"}, {}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := splitByDelimiter(append([]string{}, tt.in...), "--")
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("splitByDelimiter(%v) = %#v, want %#v", tt.in, got, tt.want)
			}
		})
	}
}

func TestSplitByDelimiterDoesNotAliasInput(t *testing.T) {
	buf := []string{"./a", "./b", "keep", "keep"}
	in := buf[:2]
	_ = splitByDelimiter(in, "--")
	if buf[2] != "keep" || buf[3] != "keep" {
		t.Fatalf("input backing array was modified: %#v", buf)
	}
}
