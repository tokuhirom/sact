package main

import "testing"

func TestExpandBrightColors(t *testing.T) {
	cases := map[string]string{
		"\x1b[92mUP\x1b[0m":     "\x1b[38;5;10mUP\x1b[0m",
		"\x1b[1;90mx\x1b[0m":    "\x1b[1;38;5;8mx\x1b[0m",
		"\x1b[103mx":            "\x1b[48;5;11mx",
		"\x1b[36mx":             "\x1b[36mx",
		"\x1b[38;5;97mx":        "\x1b[38;5;97mx",
		"\x1b[38;2;90;91;92mx":  "\x1b[38;2;90;91;92mx",
		"plain text, no escape": "plain text, no escape",
	}
	for in, want := range cases {
		if got := expandBrightColors(in); got != want {
			t.Errorf("expandBrightColors(%q) = %q, want %q", in, got, want)
		}
	}
}
