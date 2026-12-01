package renderer

import (
	"strings"
	"testing"
)

func TestRenderStandard(t *testing.T) {
	got, err := Render("A", "standard")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(got, "#####") {
		t.Fatalf("expected output to contain #####; got %q", got)
	}
}

func TestRenderBannerStyles(t *testing.T) {
	for _, banner := range []string{"standard", "shadow", "thinkertoy"} {
		if _, err := Render("Go", banner); err != nil {
			t.Errorf("Render(%q) error: %v", banner, err)
		}
	}
}

func TestInvalidBanner(t *testing.T) {
	if _, err := Render("A", "invalid"); err == nil {
		t.Fatal("expected invalid banner error")
	}
}

func TestUnsupportedCharacter(t *testing.T) {
	if _, err := Render("A🙂", "standard"); err == nil {
		t.Fatal("expected unsupported character error")
	}
}

func TestEmptyInput(t *testing.T) {
	if _, err := Render("", "standard"); err == nil {
		t.Fatal("expected empty input error")
	}
}
