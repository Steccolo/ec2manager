// EC2 Manager: GUI multipiattaforma (Windows, Linux, macOS) basata su Fyne
// per avviare, fermare e riavviare istanze EC2.

package main

import (
	"context"
	"fmt"
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
)

const prefTheme = "theme" // chiave delle preferenze per il tema scelto

const (
	apiTimeout   = 30 * time.Second // timeout di ogni chiamata AWS
	pollInterval = 3 * time.Second  // intervallo di aggiornamento dopo un'azione
	pollMaxWait  = 3 * time.Minute  // attesa massima di uno stato stabile
)

// ------------------------------------------------------------------ azioni

type ec2Action struct {
	Label string
	Run   func(ctx context.Context, c *ec2.Client, id string) error
}

var (
	actStart = ec2Action{"Avvia", func(ctx context.Context, c *ec2.Client, id string) error {
		_, err := c.StartInstances(ctx, &ec2.StartInstancesInput{InstanceIds: []string{id}})
		return err
	}}
	actStop = ec2Action{"Ferma", func(ctx context.Context, c *ec2.Client, id string) error {
		_, err := c.StopInstances(ctx, &ec2.StopInstancesInput{InstanceIds: []string{id}})
		return err
	}}
	actReboot = ec2Action{"Riavvia", func(ctx context.Context, c *ec2.Client, id string) error {
		_, err := c.RebootInstances(ctx, &ec2.RebootInstancesInput{InstanceIds: []string{id}})
		return err
	}}
)

// ------------------------------------------------------------------ tabella

var columns = []struct {
	Title string
	Width float32
}{
	{"Nome", 190}, {"ID", 200}, {"Tipo", 100}, {"Stato", 120},
	{"IP pubblico", 140}, {"IP privato", 130}, {"Avviata", 140},
}

// maxChars stima quanti caratteri entrano nella colonna.
func maxChars(col int) int {
	return int((columns[col].Width - 2*cellPadX) / 7.5)
}

func cellText(inst *Instance, col int) string {
	switch col {
	case 0:
		return inst.Name
	case 1:
		return inst.ID
	case 2:
		return inst.InstanceType
	case 3:
		return inst.StateLabel()
	case 4:
		return inst.PublicIP
	case 5:
		return inst.PrivateIP
	case 6:
		return inst.LaunchTime
	}
	return ""
}

// ------------------------------------------------------------------ main

func main() {
	profiles := loadProfiles()

	// Regioni dei profili, da aggiungere alla lista se mancano.
	profileRegions := make([]string, len(profiles))
	for i, p := range profiles {
		profileRegions[i] = profileRegion(p)
	}
	regions := mergeRegions(awsRegions, profileRegions...)

	defaultRegion := profileRegions[0]
	if defaultRegion == "" {
		defaultRegion = fallbackRegion
	}

	a := app.NewWithID("io.github.steccolo.ec2manager")
	pal := themeByName(a.Preferences().StringWithFallback(prefTheme, defaultThemeName))
	a.Settings().SetTheme(newAppTheme(pal))
	w := a.NewWindow("EC2 Manager")

	// Stato condiviso: va letto e scritto SOLO sul thread della UI
	// (nei gestori di eventi o dentro fyne.Do).
	var (
		items         []Instance
		selectedID    string
		activeClient  *ec2.Client // client che ha prodotto i dati in tabella
		activeProfile string
		activeRegion  string
		refreshing    bool
	)

	var (
		profileSel *widget.Select
		regionSel  *widget.Select
		table      *widget.Table
		btnRefresh *widget.Button
		btnStart   *widget.Button
		btnStop    *widget.Button
		btnReboot  *widget.Button
	)

	// Etichette disegnate col colore "Label" del tema.
	var labels []*canvas.Text
	newLabel := func(s string) *canvas.Text {
		t := canvas.NewText(s, pal.Label)
		t.TextStyle = fyne.TextStyle{Bold: true}
		t.TextSize = 13
		labels = append(labels, t)
		return t
	}

	status := widget.NewLabel("Seleziona profilo e regione, poi clicca Aggiorna.")
	status.Truncation = fyne.TextTruncateEllipsis
	if !hasSharedConfig() {
		status.SetText("Nessuna configurazione AWS trovata (~/.aws/credentials o ~/.aws/config): " +
			"esegui \"aws configure\" o \"aws configure sso\", poi riavvia EC2 Manager.")
		status.Importance = widget.DangerImportance
	}
	setStatus := func(s string) { status.SetText(s) }

	currentInstance := func() *Instance {
		if i := findInstance(items, selectedID); i >= 0 {
			return &items[i]
		}
		return nil
	}

	updateButtons := func() {
		if btnStart == nil {
			return
		}
		inst := currentInstance()
		usable := inst != nil && activeClient != nil && !refreshing
		setEnabled := func(b *widget.Button, on bool) {
			if on {
				b.Enable()
			} else {
				b.Disable()
			}
		}
		setEnabled(btnStart, usable && inst.State == "stopped")
		setEnabled(btnStop, usable && inst.State == "running")
		setEnabled(btnReboot, usable && inst.State == "running")
		setEnabled(btnRefresh, !refreshing)
	}

	// applyItems mostra i nuovi dati mantenendo selezionata la stessa istanza.
	applyItems := func(list []Instance) {
		items = list
		if findInstance(items, selectedID) < 0 {
			selectedID = ""
			table.UnselectAll()
		}
		table.Refresh()
		updateButtons()
	}

	doRefresh := func() {
		if refreshing {
			return
		}
		profile, region := profileSel.Selected, regionSel.Selected
		if profile == "" || region == "" {
			setStatus("Seleziona profilo e regione.")
			return
		}

		refreshing = true
		updateButtons()
		setStatus(fmt.Sprintf("Caricamento %s @ %s...", profile, region))

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
			defer cancel()

			client, err := newEC2Client(ctx, profile, region)
			var list []Instance
			if err == nil {
				list, err = fetchInstances(ctx, client)
			}

			fyne.Do(func() {
				refreshing = false
				if err != nil {
					// Svuota la tabella: i dati vecchi apparterrebbero
					// a un profilo/regione diversi da quelli selezionati.
					activeClient, activeProfile, activeRegion = nil, "", ""
					applyItems(nil)
					setStatus(fmt.Sprintf("Errore (%s @ %s): %v", profile, region, err))
					return
				}
				activeClient, activeProfile, activeRegion = client, profile, region
				applyItems(list)
				setStatus(fmt.Sprintf("%d istanze — %s @ %s — %s",
					len(list), profile, region, time.Now().Format("15:04:05")))
			})
		}()
	}

	// pollUntilStable aggiorna la tabella finché l'istanza non raggiunge uno
	// stato stabile. Gira in una goroutine.
	pollUntilStable := func(client *ec2.Client, act ec2Action, inst Instance) {
		deadline := time.Now().Add(pollMaxWait)
		for {
			time.Sleep(pollInterval)

			ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
			list, err := fetchInstances(ctx, client)
			cancel()
			if err != nil {
				fyne.Do(func() { setStatus("Errore durante l'aggiornamento: " + err.Error()) })
				return
			}

			idx := findInstance(list, inst.ID)
			var final string
			switch {
			case idx < 0:
				final = fmt.Sprintf("%s: istanza %q non più presente.", act.Label, inst.Name)
			case isStableState(list[idx].State):
				final = fmt.Sprintf("%s completato: %q è %s.", act.Label, inst.Name, list[idx].StateLabel())
			case time.Now().After(deadline):
				final = fmt.Sprintf("%s: %q è ancora %s dopo %v, aggiorna più tardi.",
					act.Label, inst.Name, list[idx].StateLabel(), pollMaxWait)
			}

			fyne.Do(func() {
				// Applica solo se l'utente non è passato ad altro profilo/regione.
				if activeClient == client && !refreshing {
					applyItems(list)
					if final == "" {
						setStatus(fmt.Sprintf("%s in corso: %q è %s...",
							act.Label, inst.Name, list[idx].StateLabel()))
					}
				}
				if final != "" {
					setStatus(final)
				}
			})
			if final != "" {
				return
			}
		}
	}

	doAction := func(act ec2Action) {
		inst := currentInstance()
		client := activeClient
		if inst == nil || client == nil || refreshing {
			return
		}
		target := *inst // copia: items può cambiare nel frattempo
		msg := fmt.Sprintf("%s l'istanza %q (%s)?\n\nProfilo: %s\nRegione: %s",
			act.Label, target.Name, target.ID, activeProfile, activeRegion)
		dialog.ShowConfirm("Conferma", msg, func(ok bool) {
			if !ok {
				return
			}
			setStatus(fmt.Sprintf("Invio comando %s per %q...", act.Label, target.Name))
			go func() {
				ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
				err := act.Run(ctx, client, target.ID)
				cancel()
				if err != nil {
					fyne.Do(func() { setStatus(fmt.Sprintf("Errore %s: %v", act.Label, err)) })
					return
				}
				fyne.Do(func() {
					setStatus(fmt.Sprintf("%s inviato per %q, attendo il nuovo stato...", act.Label, target.Name))
				})
				pollUntilStable(client, act, target)
			}()
		}, w)
	}

	// --- widget

	regionSel = widget.NewSelect(regions, nil)
	regionSel.SetSelected(defaultRegion)

	// Quando cambia il profilo, preseleziona la sua regione (se configurata).
	profileSel = widget.NewSelect(profiles, func(p string) {
		for i, name := range profiles {
			if name == p && profileRegions[i] != "" {
				regionSel.SetSelected(profileRegions[i])
			}
		}
	})
	profileSel.SetSelected(profiles[0])

	btnRefresh = widget.NewButtonWithIcon("Aggiorna", theme.ViewRefreshIcon(), doRefresh)
	btnRefresh.Importance = widget.HighImportance
	btnStart = widget.NewButtonWithIcon("Avvia", theme.MediaPlayIcon(), func() { doAction(actStart) })
	btnStop = widget.NewButtonWithIcon("Ferma", theme.MediaStopIcon(), func() { doAction(actStop) })
	btnReboot = widget.NewButtonWithIcon("Riavvia", theme.MediaReplayIcon(), func() { doAction(actReboot) })

	cellOf := func(o fyne.CanvasObject) *tableCell {
		return o.(*fyne.Container).Layout.(*tableCell)
	}
	table = widget.NewTableWithHeaders(
		func() (int, int) { return len(items), len(columns) },
		func() fyne.CanvasObject { return newTableCell(rowHeight).obj },
		func(id widget.TableCellID, o fyne.CanvasObject) {
			c := cellOf(o)
			if id.Row >= len(items) {
				c.set("", pal.Row, pal.Text, fyne.TextStyle{}, 13, nil, nil)
				return
			}
			inst := &items[id.Row]

			// Tutta la riga selezionata è evidenziata, con la barra nella prima colonna.
			selected := inst.ID == selectedID
			bg := pal.Row
			if id.Row%2 == 1 {
				bg = pal.RowAlt
			}
			var bar color.Color
			if selected {
				bg = pal.Selected
				if id.Col == 0 {
					bar = pal.SelBar
				}
			}

			text := cellText(inst, id.Col)
			fg := pal.CellText
			style := fyne.TextStyle{}
			size := float32(13)
			var pill color.Color
			switch id.Col {
			case 0:
				fg = pal.Text
				style.Bold = true
			case 1, 4, 5:
				style.Monospace = true
				size = 12
			case 3:
				pillBg, pillFg := pal.pillColors(inst.State)
				pill, fg = pillBg, pillFg
				text = inst.State
				style.Bold = true
				size = 12
			}
			if text == "" || text == "-" {
				text, fg, pill = "—", pal.DimText, nil
			}
			c.set(fit(text, maxChars(id.Col)), bg, fg, style, size, bar, pill)
		},
	)
	table.ShowHeaderColumn = false
	table.CreateHeader = func() fyne.CanvasObject { return newTableCell(headerHeight).obj }
	table.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		title := ""
		if id.Col >= 0 && id.Col < len(columns) {
			title = columns[id.Col].Title
		}
		cellOf(o).set(title, pal.HeaderBg, pal.HeaderText, fyne.TextStyle{Bold: true}, 12, nil, nil)
	}
	for i, c := range columns {
		table.SetColumnWidth(i, c.Width)
	}
	table.OnSelected = func(id widget.TableCellID) {
		if id.Row >= 0 && id.Row < len(items) {
			selectedID = items[id.Row].ID
			table.Refresh()
			updateButtons()
		}
	}

	toolbar := container.NewHBox(
		container.NewCenter(newLabel("Profilo")), profileSel,
		container.NewCenter(newLabel("Regione")), regionSel,
		btnRefresh,
		layout.NewSpacer(),
		btnStart, btnStop, btnReboot,
	)

	footerBg := canvas.NewRectangle(pal.FooterBg)
	footer := container.NewStack(footerBg, status)

	// --- temi

	var themeMenu *fyne.Menu
	themeItems := map[string]*fyne.MenuItem{}
	applyTheme := func(p *palette) {
		pal = p
		a.Settings().SetTheme(newAppTheme(p))
		a.Preferences().SetString(prefTheme, p.Name)
		for _, l := range labels {
			l.Color = p.Label
			l.Refresh()
		}
		footerBg.FillColor = p.FooterBg
		footerBg.Refresh()
		for name, it := range themeItems {
			it.Checked = name == p.Name
		}
		themeMenu.Refresh()
		table.Refresh()
	}
	var menuItems []*fyne.MenuItem
	for i, p := range themes {
		if i > 0 && p.Dark != themes[i-1].Dark {
			menuItems = append(menuItems, fyne.NewMenuItemSeparator()) // chiari | scuri
		}
		it := fyne.NewMenuItem(p.Name, func() { applyTheme(p) })
		it.Checked = p == pal
		themeItems[p.Name] = it
		menuItems = append(menuItems, it)
	}
	themeMenu = fyne.NewMenu("Tema", menuItems...)
	w.SetMainMenu(fyne.NewMainMenu(themeMenu))

	w.SetContent(container.NewBorder(
		container.NewVBox(toolbar, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), footer),
		nil, nil,
		table,
	))
	updateButtons()
	w.Resize(fyne.NewSize(1080, 580))
	w.ShowAndRun()
}
