package main

import (
	"slices"
	"strings"
	"testing"
)

func TestUserNames(t *testing.T) {
	name := strings.Repeat("Я", 256)
	if err := validateUserList("Иван\r\n" + name); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"  ", name + "a"} {
		if validateUserName(bad) == nil {
			t.Errorf("expected invalid name %q", bad)
		}
	}
}

func TestParseLetters(t *testing.T) {
	input := "А, Б;В\r\nГ\tД"
	if err := validateLetters(input); err != nil {
		t.Fatal(err)
	}
	if got := parseLetters(input); !slices.Equal(got, []rune("АБВГД")) {
		t.Fatalf("got %q", string(got))
	}
	if validateLetters("А, 5") == nil {
		t.Fatal("expected invalid letter")
	}
}
