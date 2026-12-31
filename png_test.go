package main

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func TestPNGOutput(t *testing.T) {
	src := image.NewNRGBA(image.Rect(0, 0, 1, 1))
	want := color.NRGBA{R: 10, G: 20, B: 30, A: 128}
	src.SetNRGBA(0, 0, want)
	var out bytes.Buffer
	if err := encodeImage(&out, src, 75, true); err != nil {
		t.Fatal(err)
	}
	got, err := png.Decode(&out)
	if err != nil {
		t.Fatal(err)
	}
	if pixel := color.NRGBAModel.Convert(got.At(0, 0)); pixel != want {
		t.Errorf("pixel = %v, want %v", pixel, want)
	}
	if err := encodeImage(&out, src, 75, false); err != nil {
		t.Fatal(err)
	}
	if _, err := jpeg.Decode(&out); err != nil {
		t.Fatalf("default output is not JPEG: %v", err)
	}
}

func TestPNGOutputName(t *testing.T) {
	if got := outputName("test.photo.jpg", true); got != "test.photo.png" {
		t.Errorf("PNG name: %q", got)
	}
	if got := outputName("test.photo.jpg", false); got != "test.photo.jpg" {
		t.Errorf("default name: %q", got)
	}
}
