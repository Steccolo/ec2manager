package main

// Celle della tabella disegnate con i colori del tema: righe alternate, riga
// selezionata con barra laterale e pillole colorate per lo stato.

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
)

const (
	rowHeight    = 40
	headerHeight = 36
	cellPadX     = 14
	pillHeight   = 22
	pillPadX     = 10
	selBarWidth  = 3
)

// tableCell è una cella con sfondo, barra di selezione, pillola opzionale e testo.
type tableCell struct {
	height  float32
	hasPill bool
	bg      *canvas.Rectangle
	bar     *canvas.Rectangle
	pill    *canvas.Rectangle
	text    *canvas.Text
	obj     *fyne.Container
}

func newTableCell(height float32) *tableCell {
	c := &tableCell{
		height: height,
		bg:     canvas.NewRectangle(color.Transparent),
		bar:    canvas.NewRectangle(color.Transparent),
		pill:   canvas.NewRectangle(color.Transparent),
		text:   canvas.NewText("", color.Black),
	}
	c.pill.CornerRadius = pillHeight / 2
	c.text.TextSize = 13
	c.obj = container.New(c, c.bg, c.bar, c.pill, c.text)
	return c
}

// set aggiorna contenuto e colori. pillBg nil = nessuna pillola.
func (c *tableCell) set(s string, bg, fg color.Color, style fyne.TextStyle, size float32,
	bar color.Color, pillBg color.Color) {
	c.bg.FillColor = bg
	c.bar.FillColor = bar
	if bar == nil {
		c.bar.FillColor = color.Transparent
	}
	c.hasPill = pillBg != nil
	c.pill.FillColor = color.Transparent
	if c.hasPill {
		c.pill.FillColor = pillBg
	}
	c.text.Text = s
	c.text.Color = fg
	c.text.TextStyle = style
	c.text.TextSize = size
	c.obj.Refresh()
}

// Layout implementa fyne.Layout.
func (c *tableCell) Layout(_ []fyne.CanvasObject, size fyne.Size) {
	c.bg.Move(fyne.NewPos(0, 0))
	c.bg.Resize(size)
	c.bar.Move(fyne.NewPos(0, 0))
	c.bar.Resize(fyne.NewSize(selBarWidth, size.Height))

	ts := c.text.MinSize()
	x := float32(cellPadX)
	if c.hasPill {
		x += pillPadX
		c.pill.Move(fyne.NewPos(cellPadX, (size.Height-pillHeight)/2))
		c.pill.Resize(fyne.NewSize(ts.Width+2*pillPadX, pillHeight))
	} else {
		c.pill.Resize(fyne.NewSize(0, 0))
	}
	c.text.Move(fyne.NewPos(x, (size.Height-ts.Height)/2))
	c.text.Resize(ts)
}

// MinSize implementa fyne.Layout.
func (c *tableCell) MinSize(_ []fyne.CanvasObject) fyne.Size {
	return fyne.NewSize(40, c.height)
}

// fit tronca s a max caratteri, aggiungendo "…" se serve.
func fit(s string, max int) string {
	r := []rune(s)
	if max < 2 || len(r) <= max {
		return s
	}
	return string(r[:max-1]) + "…"
}
