package main

import (
	"image/color"
	"reflect"
	"testing"

	"fyne.io/fyne/v2/test"
	"fyne.io/fyne/v2/theme"
)

func TestHex(t *testing.T) {
	if got := hex("#0284c7"); got != (color.NRGBA{0x02, 0x84, 0xc7, 0xff}) {
		t.Fatalf("hex = %v", got)
	}
	for _, bad := range []string{"", "0284c7", "#0284c", "#zzzzzz"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("hex(%q) avrebbe dovuto andare in panic", bad)
				}
			}()
			hex(bad)
		}()
	}
}

// Ogni tema deve avere un nome unico e tutti i colori impostati (opachi).
func TestThemesComplete(t *testing.T) {
	if len(themes) != 7 {
		t.Fatalf("attesi 7 temi, trovati %d", len(themes))
	}
	seen := map[string]bool{}
	for _, p := range themes {
		if p.Name == "" || seen[p.Name] {
			t.Fatalf("nome tema vuoto o duplicato: %q", p.Name)
		}
		seen[p.Name] = true
		v := reflect.ValueOf(*p)
		for i := 0; i < v.NumField(); i++ {
			if c, ok := v.Field(i).Interface().(color.NRGBA); ok && c.A != 0xff {
				t.Errorf("%s: colore %s non impostato", p.Name, v.Type().Field(i).Name)
			}
		}
	}
	if !seen[defaultThemeName] {
		t.Fatalf("tema predefinito %q assente", defaultThemeName)
	}
}

func TestThemeByName(t *testing.T) {
	if themeByName("Nord").Name != "Nord" {
		t.Fatal("Nord non trovato")
	}
	if themeByName("inesistente").Name != defaultThemeName {
		t.Fatal("un nome sconosciuto deve dare il tema predefinito")
	}
}

func TestAppThemeColors(t *testing.T) {
	test.NewTempApp(t) // il tema base di Fyne richiede un'app avviata
	p := themeByName("Nord")
	th := newAppTheme(p)
	if th.Color(theme.ColorNameBackground, theme.VariantLight) != p.Background {
		t.Error("sfondo errato")
	}
	if th.Color(theme.ColorNamePrimary, theme.VariantLight) != p.Primary {
		t.Error("primario errato")
	}
	if th.Color(theme.ColorNameShadow, theme.VariantLight) == nil {
		t.Error("i colori non mappati devono venire dal tema base")
	}
}

func TestPillColors(t *testing.T) {
	p := themeByName("Dark Slate")
	if bg, fg := p.pillColors("running"); bg != p.RunBg || fg != p.RunText {
		t.Error("running")
	}
	if bg, _ := p.pillColors("stopping"); bg != p.PendBg {
		t.Error("stopping deve usare i colori di pending")
	}
	if bg, fg := p.pillColors("terminated"); bg != p.HeaderBg || fg != p.DimText {
		t.Error("terminated")
	}
}

func TestFit(t *testing.T) {
	if fit("abc", 5) != "abc" || fit("abcdef", 4) != "abc…" || fit("àèìòù", 3) != "àè…" {
		t.Fatal("fit errato")
	}
}
