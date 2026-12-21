package theme

import (
	"math"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var hexColor = regexp.MustCompile("#[0-9A-Fa-f]{6}")

func TestNoRawHexOutsideTheme(t *testing.T) {
	root := filepath.Join("..", "..")
	var offenders []string
	err := filepath.WalkDir(root, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			switch d.Name() {
			case ".git", "frontend", "spikes", "node_modules", "build":
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel := filepath.ToSlash(path)
		if strings.HasSuffix(rel, "ui/theme/theme.go") {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if hexColor.Match(data) {
			offenders = append(offenders, rel)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(offenders) > 0 {
		t.Errorf("raw hex outside ui/theme: %v", offenders)
	}
}

func luminance(r, g, b uint8) float64 {
	lin := func(v uint8) float64 {
		c := float64(v) / 255
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*lin(r) + 0.7152*lin(g) + 0.0722*lin(b)
}

func ratio(a, b [3]uint8) float64 {
	la := luminance(a[0], a[1], a[2])
	lb := luminance(b[0], b[1], b[2])
	return (math.Max(la, lb) + 0.05) / (math.Min(la, lb) + 0.05)
}

func rgbOf(c interface{ RGB() }) [3]uint8 { return [3]uint8{} }

func TestContrastPins(t *testing.T) {
	light, dark := Light(), Dark()
	cases := []struct {
		name               string
		accent, accentText [3]uint8
		bg, text           [3]uint8
	}{
		{"light",
			[3]uint8{light.Accent.R, light.Accent.G, light.Accent.B},
			[3]uint8{light.AccentText.R, light.AccentText.G, light.AccentText.B},
			[3]uint8{light.Background.R, light.Background.G, light.Background.B},
			[3]uint8{light.Text.R, light.Text.G, light.Text.B}},
		{"dark",
			[3]uint8{dark.Accent.R, dark.Accent.G, dark.Accent.B},
			[3]uint8{dark.AccentText.R, dark.AccentText.G, dark.AccentText.B},
			[3]uint8{dark.Background.R, dark.Background.G, dark.Background.B},
			[3]uint8{dark.Text.R, dark.Text.G, dark.Text.B}},
	}
	for _, c := range cases {
		if r := ratio(c.accent, c.accentText); r < 4.5 {
			t.Errorf("%s: AccentText on Accent = %.2f, want >= 4.5", c.name, r)
		}
		if r := ratio(c.bg, c.text); r < 7 {
			t.Errorf("%s: body text on background = %.2f, want >= 7", c.name, r)
		}
	}
}
