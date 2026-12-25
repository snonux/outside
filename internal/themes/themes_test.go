package themes

import (
	"math"
	"strconv"
	"testing"
)

func lum(hex string) float64 {
	sum := 0.0
	for i, w := range []float64{0.2126, 0.7152, 0.0722} {
		n, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		c := float64(n) / 255
		if c <= 0.04045 {
			c /= 12.92
		} else {
			c = math.Pow((c+0.055)/1.055, 2.4)
		}
		sum += w * c
	}
	return sum
}

func contrast(a, b string) float64 {
	x, y := lum(a), lum(b)
	return (math.Max(x, y) + 0.05) / (math.Min(x, y) + 0.05)
}

func TestContrast(t *testing.T) {
	if len(All()) < 20 {
		t.Fatal("themes are missing")
	}
	for _, th := range All() {
		for role, c := range th.Colors {
			switch role {
			case "background", "surface", "raised", "border", "glow", "accent_text":
				continue
			}
			for _, ground := range []string{"background", "surface", "raised"} {
				if got := contrast(c, th.Colors[ground]); got < 4.45 {
					t.Errorf("%s: %s on %s is %.2f:1", th.Name, role, ground, got)
				}
			}
		}
		if got := contrast(th.Colors["accent_text"], th.Colors["accent"]); got < 4.45 {
			t.Errorf("%s: accent_text %.2f:1", th.Name, got)
		}
	}
}

func TestFind(t *testing.T) {
	if th, ok := Find("", true); !ok || th.Name != "dark" {
		t.Error(th.Name)
	}
	if th, ok := Find("system", false); !ok || th.Name != "light" {
		t.Error(th.Name)
	}
	if _, ok := Find("nope", false); ok {
		t.Error("found a theme that is not there")
	}
}
