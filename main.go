// EC2 Manager: GUI multipiattaforma (Windows, Linux, macOS) basata su Fyne
// per avviare, fermare e riavviare istanze EC2.

package main

import (
	"context"
	"fmt"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/layout"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/aws/aws-sdk-go-v2/service/ec2/types"
)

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
	{"Nome", 200}, {"ID", 170}, {"Tipo", 100}, {"Stato", 120},
	{"IP pubblico", 120}, {"IP privato", 120}, {"Avviata", 130},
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

func stateImportance(state string) widget.Importance {
	switch types.InstanceStateName(state) {
	case types.InstanceStateNameRunning:
		return widget.SuccessImportance
	case types.InstanceStateNamePending, types.InstanceStateNameStopping,
		types.InstanceStateNameShuttingDown:
		return widget.WarningImportance
	case types.InstanceStateNameStopped, types.InstanceStateNameTerminated:
		return widget.LowImportance
	}
	return widget.MediumImportance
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

	table = widget.NewTableWithHeaders(
		func() (int, int) { return len(items), len(columns) },
		func() fyne.CanvasObject {
			l := widget.NewLabel("")
			l.Truncation = fyne.TextTruncateEllipsis
			return l
		},
		func(id widget.TableCellID, o fyne.CanvasObject) {
			l := o.(*widget.Label)
			if id.Row >= len(items) {
				l.SetText("")
				return
			}
			inst := &items[id.Row]
			l.Importance = widget.MediumImportance
			if id.Col == 3 {
				l.Importance = stateImportance(inst.State)
			}
			// Evidenzia tutta la riga selezionata, non solo la cella.
			l.TextStyle = fyne.TextStyle{Bold: inst.ID == selectedID}
			l.SetText(cellText(inst, id.Col))
		},
	)
	table.ShowHeaderColumn = false
	table.CreateHeader = func() fyne.CanvasObject {
		return widget.NewLabelWithStyle("", fyne.TextAlignLeading, fyne.TextStyle{Bold: true})
	}
	table.UpdateHeader = func(id widget.TableCellID, o fyne.CanvasObject) {
		if id.Col >= 0 && id.Col < len(columns) {
			o.(*widget.Label).SetText(columns[id.Col].Title)
		}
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
		widget.NewLabel("Profilo:"), profileSel,
		widget.NewLabel("Regione:"), regionSel,
		btnRefresh,
		layout.NewSpacer(),
		btnStart, btnStop, btnReboot,
	)

	w.SetContent(container.NewBorder(
		container.NewVBox(toolbar, widget.NewSeparator()),
		container.NewVBox(widget.NewSeparator(), status),
		nil, nil,
		table,
	))
	updateButtons()
	w.Resize(fyne.NewSize(1080, 580))
	w.ShowAndRun()
}
