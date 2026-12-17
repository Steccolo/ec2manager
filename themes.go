package main

// Temi dell'interfaccia, ricavati dai mockup Penpot ("EC2 Manager - <tema>.svg").

import (
	"fmt"
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/theme"
)

// palette raccoglie i colori di un tema, con i nomi dei ruoli del mockup.
type palette struct {
	Name string
	Dark bool

	Background  color.NRGBA // sfondo finestra
	Line        color.NRGBA // separatori e bordi delle righe
	Text        color.NRGBA // testo principale (valori delle select, nomi)
	Label       color.NRGBA // etichette ("Profilo", "Regione")
	InputBg     color.NRGBA // sfondo di select e campi
	InputBorder color.NRGBA
	PlaceHolder color.NRGBA

	ButtonBg     color.NRGBA
	DisabledBg   color.NRGBA // pulsante disabilitato
	DisabledText color.NRGBA
	Primary      color.NRGBA // pulsante principale e accento
	OnPrimary    color.NRGBA // testo sul colore primario

	HeaderBg   color.NRGBA // intestazione della tabella
	HeaderText color.NRGBA
	Row        color.NRGBA // righe pari
	RowAlt     color.NRGBA // righe dispari
	Selected   color.NRGBA // riga selezionata
	SelBar     color.NRGBA // barra a sinistra della riga selezionata
	CellText   color.NRGBA // testo delle celle (ID, tipo, IP)
	DimText    color.NRGBA // valori assenti ("—")

	RunBg, RunText   color.NRGBA // pillola "running"
	StopBg, StopText color.NRGBA // pillola "stopped"
	PendBg, PendText color.NRGBA // pillola "pending"/"stopping"

	FooterBg   color.NRGBA // barra di stato
	FooterText color.NRGBA
}

// hex converte "#rrggbb" in colore; va in panic su input non valido
// (i valori sono costanti del sorgente, verificati dai test).
func hex(s string) color.NRGBA {
	var r, g, b uint8
	if len(s) != 7 || s[0] != '#' {
		panic("colore non valido: " + s)
	}
	if _, err := fmt.Sscanf(s[1:], "%02x%02x%02x", &r, &g, &b); err != nil {
		panic("colore non valido: " + s)
	}
	return color.NRGBA{R: r, G: g, B: b, A: 0xff}
}

func withAlpha(c color.NRGBA, a uint8) color.NRGBA {
	c.A = a
	return c
}

const defaultThemeName = "Light migliorato"

// themes è l'elenco dei temi, nell'ordine mostrato nel menu.
var themes = []*palette{
	{
		Name:       "Light migliorato",
		Background: hex("#ffffff"), Line: hex("#eaecf0"), Text: hex("#101828"), Label: hex("#667085"),
		InputBg: hex("#ffffff"), InputBorder: hex("#d0d5dd"), PlaceHolder: hex("#98a2b3"),
		ButtonBg: hex("#f2f4f7"), DisabledBg: hex("#f9fafb"), DisabledText: hex("#d0d5dd"),
		Primary: hex("#0284c7"), OnPrimary: hex("#ffffff"),
		HeaderBg: hex("#f9fafb"), HeaderText: hex("#475467"),
		Row: hex("#ffffff"), RowAlt: hex("#fcfcfd"), Selected: hex("#f0f9ff"), SelBar: hex("#0284c7"),
		CellText: hex("#344054"), DimText: hex("#98a2b3"),
		RunBg: hex("#ecfdf3"), RunText: hex("#067647"),
		StopBg: hex("#fef3f2"), StopText: hex("#b42318"),
		PendBg: hex("#fffaeb"), PendText: hex("#b54708"),
		FooterBg: hex("#f2f4f7"), FooterText: hex("#667085"),
	},
	{
		// Il mockup "Light" non ha righe né pillole: quei colori vengono da "Light migliorato".
		Name:       "Light",
		Background: hex("#ffffff"), Line: hex("#e4e7ec"), Text: hex("#101828"), Label: hex("#344054"),
		InputBg: hex("#ffffff"), InputBorder: hex("#d0d5dd"), PlaceHolder: hex("#667085"),
		ButtonBg: hex("#f2f4f7"), DisabledBg: hex("#f2f4f7"), DisabledText: hex("#98a2b3"),
		Primary: hex("#0284c7"), OnPrimary: hex("#ffffff"),
		HeaderBg: hex("#f9fafb"), HeaderText: hex("#475467"),
		Row: hex("#ffffff"), RowAlt: hex("#ffffff"), Selected: hex("#f0f9ff"), SelBar: hex("#0284c7"),
		CellText: hex("#101828"), DimText: hex("#98a2b3"),
		RunBg: hex("#ecfdf3"), RunText: hex("#067647"),
		StopBg: hex("#fef3f2"), StopText: hex("#b42318"),
		PendBg: hex("#fffaeb"), PendText: hex("#b54708"),
		FooterBg: hex("#f9fafb"), FooterText: hex("#475467"),
	},
	{
		Name:       "AWS Console",
		Background: hex("#ffffff"), Line: hex("#e9ebed"), Text: hex("#16191f"), Label: hex("#5f6b7a"),
		InputBg: hex("#ffffff"), InputBorder: hex("#8c8c94"), PlaceHolder: hex("#8d99a8"),
		ButtonBg: hex("#f2f8fd"), DisabledBg: hex("#ffffff"), DisabledText: hex("#9ba7b6"),
		Primary: hex("#ff9900"), OnPrimary: hex("#16191f"),
		HeaderBg: hex("#fafafa"), HeaderText: hex("#414d5c"),
		Row: hex("#ffffff"), RowAlt: hex("#ffffff"), Selected: hex("#f2f8fd"), SelBar: hex("#ff9900"),
		CellText: hex("#16191f"), DimText: hex("#8d99a8"),
		RunBg: hex("#effff1"), RunText: hex("#037f0c"),
		StopBg: hex("#fff7f7"), StopText: hex("#d91515"),
		PendBg: hex("#fffce6"), PendText: hex("#8d6605"),
		FooterBg: hex("#fafafa"), FooterText: hex("#5f6b7a"),
	},
	{
		Name:       "Solarized Light",
		Background: hex("#fdf6e3"), Line: hex("#eee8d5"), Text: hex("#073642"), Label: hex("#657b83"),
		InputBg: hex("#fffbf0"), InputBorder: hex("#d9d2be"), PlaceHolder: hex("#93a1a1"),
		ButtonBg: hex("#fffbf0"), DisabledBg: hex("#f5efdc"), DisabledText: hex("#c9c2ae"),
		Primary: hex("#268bd2"), OnPrimary: hex("#fdf6e3"),
		HeaderBg: hex("#f5efdc"), HeaderText: hex("#657b83"),
		Row: hex("#fdf6e3"), RowAlt: hex("#fbf3de"), Selected: hex("#e6f0f5"), SelBar: hex("#268bd2"),
		CellText: hex("#586e75"), DimText: hex("#93a1a1"),
		RunBg: hex("#eef2d6"), RunText: hex("#6b7a00"),
		StopBg: hex("#f8e1dc"), StopText: hex("#dc322f"),
		PendBg: hex("#f6eccc"), PendText: hex("#9a7400"),
		FooterBg: hex("#eee8d5"), FooterText: hex("#657b83"),
	},
	{
		Name: "Dark Slate", Dark: true,
		Background: hex("#0f172a"), Line: hex("#1e293b"), Text: hex("#f1f5f9"), Label: hex("#94a3b8"),
		InputBg: hex("#1e293b"), InputBorder: hex("#334155"), PlaceHolder: hex("#64748b"),
		ButtonBg: hex("#1e293b"), DisabledBg: hex("#0f172a"), DisabledText: hex("#475569"),
		Primary: hex("#38bdf8"), OnPrimary: hex("#0f172a"),
		HeaderBg: hex("#111c33"), HeaderText: hex("#94a3b8"),
		Row: hex("#0f172a"), RowAlt: hex("#111a2e"), Selected: hex("#12304a"), SelBar: hex("#38bdf8"),
		CellText: hex("#cbd5e1"), DimText: hex("#64748b"),
		RunBg: hex("#052e1c"), RunText: hex("#4ade80"),
		StopBg: hex("#3b0d0d"), StopText: hex("#f87171"),
		PendBg: hex("#3a2504"), PendText: hex("#fbbf24"),
		FooterBg: hex("#020617"), FooterText: hex("#94a3b8"),
	},
	{
		Name: "Nord", Dark: true,
		Background: hex("#2e3440"), Line: hex("#3b4252"), Text: hex("#eceff4"), Label: hex("#a3abb9"),
		InputBg: hex("#3b4252"), InputBorder: hex("#4c566a"), PlaceHolder: hex("#6c7689"),
		ButtonBg: hex("#3b4252"), DisabledBg: hex("#2e3440"), DisabledText: hex("#4c566a"),
		Primary: hex("#88c0d0"), OnPrimary: hex("#2e3440"),
		HeaderBg: hex("#323845"), HeaderText: hex("#a3abb9"),
		Row: hex("#2e3440"), RowAlt: hex("#313744"), Selected: hex("#3b4a5c"), SelBar: hex("#88c0d0"),
		CellText: hex("#d8dee9"), DimText: hex("#6c7689"),
		RunBg: hex("#3a4a3a"), RunText: hex("#a3be8c"),
		StopBg: hex("#4a3439"), StopText: hex("#bf616a"),
		PendBg: hex("#4a4434"), PendText: hex("#ebcb8b"),
		FooterBg: hex("#272c36"), FooterText: hex("#a3abb9"),
	},
	{
		Name: "Solarized Dark", Dark: true,
		Background: hex("#002b36"), Line: hex("#073642"), Text: hex("#93a1a1"), Label: hex("#839496"),
		InputBg: hex("#073642"), InputBorder: hex("#2c4f57"), PlaceHolder: hex("#586e75"),
		ButtonBg: hex("#073642"), DisabledBg: hex("#002b36"), DisabledText: hex("#2c4f57"),
		Primary: hex("#268bd2"), OnPrimary: hex("#fdf6e3"),
		HeaderBg: hex("#04313c"), HeaderText: hex("#839496"),
		Row: hex("#002b36"), RowAlt: hex("#01303b"), Selected: hex("#0a4552"), SelBar: hex("#268bd2"),
		CellText: hex("#839496"), DimText: hex("#586e75"),
		RunBg: hex("#1e3a1a"), RunText: hex("#859900"),
		StopBg: hex("#3a1a1a"), StopText: hex("#dc322f"),
		PendBg: hex("#3a2e05"), PendText: hex("#b58900"),
		FooterBg: hex("#00212b"), FooterText: hex("#839496"),
	},
}

// themeByName restituisce il tema con quel nome, o quello predefinito.
func themeByName(name string) *palette {
	for _, p := range themes {
		if p.Name == name {
			return p
		}
	}
	return themeByName(defaultThemeName)
}

// pillColors restituisce sfondo e testo della pillola di stato.
func (p *palette) pillColors(state string) (bg, fg color.NRGBA) {
	switch state {
	case "running":
		return p.RunBg, p.RunText
	case "stopped":
		return p.StopBg, p.StopText
	case "pending", "stopping", "shutting-down":
		return p.PendBg, p.PendText
	}
	return p.HeaderBg, p.DimText // terminated e stati sconosciuti
}

// ------------------------------------------------------------------ fyne.Theme

// appTheme adatta una palette all'interfaccia fyne.Theme. Font, icone e
// dimensioni vengono dal tema base di Fyne (chiaro o scuro).
type appTheme struct {
	p    *palette
	base fyne.Theme
}

func newAppTheme(p *palette) *appTheme {
	return &appTheme{p: p, base: theme.DefaultTheme()}
}

func (t *appTheme) variant() fyne.ThemeVariant {
	if t.p.Dark {
		return theme.VariantDark
	}
	return theme.VariantLight
}

// Color ignora la variante chiesta dal sistema: il tema lo sceglie l'utente.
func (t *appTheme) Color(n fyne.ThemeColorName, _ fyne.ThemeVariant) color.Color {
	p := t.p
	switch n {
	case theme.ColorNameBackground:
		return p.Background
	case theme.ColorNameForeground:
		return p.Text
	case theme.ColorNameButton:
		return p.ButtonBg
	case theme.ColorNameDisabledButton:
		return p.DisabledBg
	case theme.ColorNameDisabled:
		return p.DisabledText
	case theme.ColorNameInputBackground:
		return p.InputBg
	case theme.ColorNameInputBorder:
		return p.InputBorder
	case theme.ColorNamePlaceHolder:
		return p.PlaceHolder
	case theme.ColorNamePrimary, theme.ColorNameHyperlink:
		return p.Primary
	case theme.ColorNameForegroundOnPrimary:
		return p.OnPrimary
	case theme.ColorNameFocus:
		return withAlpha(p.Primary, 0x66)
	case theme.ColorNamePressed:
		return withAlpha(p.Primary, 0x33)
	case theme.ColorNameHover:
		return withAlpha(p.Selected, 0xcc)
	case theme.ColorNameSelection:
		return p.Selected
	case theme.ColorNameSeparator:
		return p.Line
	case theme.ColorNameHeaderBackground:
		return p.HeaderBg
	case theme.ColorNameMenuBackground, theme.ColorNameOverlayBackground:
		return p.InputBg
	case theme.ColorNameScrollBar:
		return withAlpha(p.Label, 0x88)
	case theme.ColorNameSuccess:
		return p.RunText
	case theme.ColorNameWarning:
		return p.PendText
	case theme.ColorNameError:
		return p.StopText
	case theme.ColorNameForegroundOnSuccess, theme.ColorNameForegroundOnWarning,
		theme.ColorNameForegroundOnError:
		return p.Background
	}
	return t.base.Color(n, t.variant())
}

func (t *appTheme) Font(s fyne.TextStyle) fyne.Resource     { return t.base.Font(s) }
func (t *appTheme) Icon(n fyne.ThemeIconName) fyne.Resource { return t.base.Icon(n) }

func (t *appTheme) Size(n fyne.ThemeSizeName) float32 {
	switch n {
	case theme.SizeNameInputRadius, theme.SizeNameSelectionRadius:
		return 6 // angoli dei mockup
	}
	return t.base.Size(n)
}
