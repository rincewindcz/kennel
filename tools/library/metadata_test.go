package main

import (
	"compress/gzip"
	"os"
	"strings"
	"testing"
)

func TestDetails(t *testing.T) {
	home = t.TempDir()
	data = home
	root = home + "/"
	systems = map[string][4]string{"nes": {"NES", "nes", "NES", ""}}
	os.MkdirAll(home+"/roms/nes", 0755)
	os.WriteFile(home+"/roms/nes/Test.nes", []byte("test"), 0644)
	f, _ := os.Create(home + "/nes.meta.gz")
	z := gzip.NewWriter(f)
	z.Write([]byte("{\"Test\":{\"genre\":\"Action\",\"desc\":\"First\\nSecond\"}}"))
	z.Close()
	f.Close()
	scan("nes")
	b := string(read(home + "/.config/kennel/metadata/nes.tsv"))
	for _, k := range []string{"/roms/nes/Test.nes", "/art/nes/Test.jpg"} {
		if !strings.Contains(b, k+"\tTest\tAction\tFirst Second\n") {
			t.Fatal(b)
		}
	}
	if _, err := os.Stat(home + "/books"); !os.IsNotExist(err) {
		t.Fatal("unexpected Books output")
	}
}
