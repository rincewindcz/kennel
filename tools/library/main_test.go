package main

import (
	"bytes"
	"image"
	"image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fake func(*http.Request) (*http.Response, error)

func (f fake) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func TestCover(t *testing.T) {
	var buf bytes.Buffer
	png.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 50, 80)))
	client = &http.Client{Transport: fake(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "raw.githubusercontent.com" || !strings.HasSuffix(r.URL.Path, "/Named_Boxarts/Test (USA).png") {
			t.Fatal(r.URL)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(bytes.NewReader(buf.Bytes()))}, nil
	})}
	path := filepath.Join(t.TempDir(), "art", "Test.jpg")
	if err := art(path, "Nintendo - Game Boy", "Test (USA)"); err != nil {
		t.Fatal(err)
	}
	b, _ := os.ReadFile(path)
	if len(b) < 10 || b[0] != 255 {
		t.Fatal("not JPG")
	}
	if art(path, "Nintendo - Game Boy", "Test (USA)") == nil {
		t.Fatal("would overwrite")
	}
	if _, err := parse([]byte("bad")); err == nil {
		t.Fatal("bad db accepted")
	}
}
