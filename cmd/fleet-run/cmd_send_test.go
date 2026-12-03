package main

import (
	"reflect"
	"testing"
)

func TestSplitSendLines(t *testing.T) {
	cases := map[string][]string{
		"":           {""},
		"cmd":        {"cmd"},
		"cmd\n":      {"cmd"},
		"a\nb":       {"a", "b"},
		"a\r\nb\r":   {"a", "b"},
		"a\n\nb\n\n": {"a", "", "b", ""},
	}
	for in, want := range cases {
		if got := splitSendLines(in); !reflect.DeepEqual(got, want) {
			t.Errorf("splitSendLines(%q) = %q, want %q", in, got, want)
		}
	}
}
