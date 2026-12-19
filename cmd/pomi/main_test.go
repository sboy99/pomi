package main

import (
	"bytes"
	"testing"
)

func TestRunPrintsDevelopmentVersionByDefault(t *testing.T) {
	var out bytes.Buffer

	run(&out)

	if got, want := out.String(), "pomi dev\n"; got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
