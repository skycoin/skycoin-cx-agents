package main

import (
	"bytes"
	"image/png"
	"os"
	"strings"
	"testing"
)

// TestFunctionalImagesAreTheDrawnOnes checks that every committed image holds the
// pixels its function draws, so the images of the tapes come from here.
// It compares pixels rather than bytes, which a change of the PNG
// compressor in a later Go may move.
func TestFunctionalImagesAreTheDrawnOnes(t *testing.T) {
	for _, use := range imageUses {
		want := use.draw()
		for _, task := range use.tasks {
			data, err := os.ReadFile(imageFileName("../imagebench-cx", task, use.imageName))
			if err != nil {
				t.Fatal(err)
			}
			have, err := png.Decode(bytes.NewReader(data))
			if err != nil {
				t.Fatalf("%s %s: %v", task, use.imageName, err)
			}
			if have.Bounds() != want.Bounds() {
				t.Fatalf("%s %s: bounds %v, drawn %v", task, use.imageName, have.Bounds(), want.Bounds())
			}
			for y := 0; y < want.Bounds().Dy(); y++ {
				for x := 0; x < want.Bounds().Dx(); x++ {
					r1, g1, b1, a1 := have.At(x, y).RGBA()
					r2, g2, b2, a2 := want.At(x, y).RGBA()
					if r1 != r2 || g1 != g2 || b1 != b2 || a1 != a2 {
						t.Fatalf("%s %s: pixel %d,%d differs from the drawn image; run go run ./imagebench-cx.tools", task, use.imageName, x, y)
					}
				}
			}
			if len(data) > 4096 {
				t.Errorf("%s %s: %d bytes, keep test images under 4 KB", task, use.imageName, len(data))
			}
		}
	}
}

// TestFunctionalEveryTaskImageIsDrawn checks that the images line of every task
// names images drawn here for that task.
func TestFunctionalEveryTaskImageIsDrawn(t *testing.T) {
	entries, err := os.ReadDir("../imagebench-cx")
	if err != nil {
		t.Fatal(err)
	}
	drawn := map[string]bool{}
	for _, use := range imageUses {
		for _, task := range use.tasks {
			drawn[task+" /spiffs/images/"+use.imageName] = true
		}
	}
	tasks := 0
	for _, e := range entries {
		task, found := strings.CutSuffix(e.Name(), ".meta.txt")
		if !found {
			continue
		}
		tasks++
		data, err := os.ReadFile("../imagebench-cx/" + e.Name())
		if err != nil {
			t.Fatal(err)
		}
		images := ""
		for _, line := range strings.Split(string(data), "\n") {
			if value, found := strings.CutPrefix(line, "images\t"); found {
				images = value
			}
		}
		if images == "" {
			t.Errorf("%s has no images", task)
		}
		for _, path := range strings.Split(images, ",") {
			if !drawn[task+" "+path] {
				t.Errorf("%s names %s, which imagebench-cx.tools does not draw for it", task, path)
			}
		}
	}
	if tasks == 0 {
		t.Fatal("no tasks")
	}
}
