package main

import (
	"flag"
	"os"
	"strings"
	"testing"
)

// The man page must document every option.
func TestManPageListsEveryOption(t *testing.T) {
	page, err := os.ReadFile("../../docs/chomp-it.6")
	if err != nil {
		t.Fatal(err)
	}
	newFlags(&options{}).VisitAll(func(f *flag.Flag) {
		// roff writes every dash of an option as \-.
		if !strings.Contains(string(page), `\-\-`+strings.ReplaceAll(f.Name, "-", `\-`)) {
			t.Errorf("the man page does not document --%s", f.Name)
		}
	})
}
