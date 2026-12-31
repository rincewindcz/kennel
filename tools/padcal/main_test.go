package main

import "testing"

func TestCalibration(t *testing.T) {
	if _, err := parse(factory.text()); err != nil {
		t.Fatal(err)
	}
	for _, bad := range []string{"", "1 2", "127 127 127 127 90 90 90 90 6 0 3", "127 127 127 127 90 90 190 90 6 100 3", factory.text() + " 1"} {
		if _, err := parse(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	a, j := factory.axis(0, Abs{})
	if a.Min != 0 || a.Max != 255 || j.C[2] != 4364804 {
		t.Fatal("restore")
	}
	cfg := Config{125, 126, 127, 128, 90, 90, 90, 90, 6, 100, 3}
	for i := 0; i < 4; i++ {
		a, j = cfg.axis(i, Abs{})
		if a.Max-a.Min != 180 || a.Min+a.Max != int32(2*cfg[i]) || j.C[1]-j.C[0] != 12 {
			t.Fatal("center or span")
		}
	}
	cfg[9] = 150
	a, _ = cfg.axis(0, Abs{})
	if a.Max-a.Min != 120 {
		t.Fatal("gain")
	}
}
