package iteration

import "testing"

func TestRepeat(t *testing.T) {

	got := Repeat("A")
	want := "AAAAA"

	if got != want {
		t.Errorf("got: %s, want %s", got, want)
	}
}

func BenchmarkRepeat(b *testing.B) {
	for b.Loop() {
		Repeat("A")
	}
}
