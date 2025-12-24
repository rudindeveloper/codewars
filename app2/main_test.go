package main

import "testing"

func TestCheck(t *testing.T) {
	got := Check("Andrey", "ey")
	want := true
	if got != want {
		t.Errorf("Check('Andrey', 'ey') = %v, want = %v", got, want)
	}

	got = Check("Andrey", "aa")
	want = false

	if got != want {
		t.Errorf("Check('Andrey', 'aa') = %v, want %v", got, want)
	}
}
