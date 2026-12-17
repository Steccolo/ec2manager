//go:build windows

// Il manifest (Common Controls v6) è obbligatorio per walk: senza, la GUI
// non parte. "go generate" lo compila in rsrc.syso, che "go build" include.
//go:generate go run github.com/akavel/rsrc@v0.10.2 -manifest ec2manager.manifest -o rsrc.syso

package main

import (
	"context"
	"fmt"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/ec2"
	"github.com/lxn/walk"
	dcl "github.com/lxn/walk/declarative"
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

// ------------------------------------------------------------------ table model

type InstanceModel struct {
	walk.TableModelBase
	items []Instance
}

func (m *InstanceModel) RowCount() int { return len(m.items) }

func (m *InstanceModel) Value(row, col int) interface{} {
	inst := &m.items[row]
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

	defaultRegionIdx := regionIndex(regions, profileRegions[0])
	if defaultRegionIdx < 0 {
		defaultRegionIdx = regionIndex(regions, fallbackRegion)
	}

	model := &InstanceModel{}

	// Stato condiviso: va letto e scritto SOLO sul thread della UI
	// (nei gestori di eventi o dentro mw.Synchronize).
	var (
		activeClient  *ec2.Client // client che ha prodotto i dati in tabella
		activeProfile string
		activeRegion  string
		refreshing    bool
	)

	var (
		mw         *walk.MainWindow
		profileCB  *walk.ComboBox
		regionCB   *walk.ComboBox
		tableView  *walk.TableView
		statusBar  *walk.StatusBarItem
		btnRefresh *walk.PushButton
		btnStart   *walk.PushButton
		btnStop    *walk.PushButton
		btnReboot  *walk.PushButton
	)

	setStatus := func(s string) {
		if statusBar != nil {
			statusBar.SetText(s)
		}
	}

	currentInstance := func() *Instance {
		if tableView == nil {
			return nil
		}
		idx := tableView.CurrentIndex()
		if idx < 0 || idx >= len(model.items) {
			return nil
		}
		return &model.items[idx]
	}

	updateButtons := func() {
		if btnStart == nil {
			return
		}
		inst := currentInstance()
		usable := inst != nil && activeClient != nil && !refreshing
		running, stopped := false, false
		if usable {
			running = inst.State == "running"
			stopped = inst.State == "stopped"
		}
		btnStart.SetEnabled(stopped)
		btnStop.SetEnabled(running)
		btnReboot.SetEnabled(running)
		btnRefresh.SetEnabled(!refreshing)
	}

	// applyItems mostra i nuovi dati mantenendo selezionata la stessa istanza.
	applyItems := func(items []Instance) {
		var selectedID string
		if inst := currentInstance(); inst != nil {
			selectedID = inst.ID
		}
		model.items = items
		model.PublishRowsReset()
		tableView.SetCurrentIndex(findInstance(items, selectedID))
		updateButtons()
	}

	doRefresh := func() {
		if refreshing {
			return
		}
		pi, ri := profileCB.CurrentIndex(), regionCB.CurrentIndex()
		if pi < 0 || ri < 0 {
			setStatus("Seleziona profilo e regione.")
			return
		}
		profile, region := profiles[pi], regions[ri]

		refreshing = true
		updateButtons()
		setStatus(fmt.Sprintf("Caricamento %s @ %s...", profile, region))

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
			defer cancel()

			client, err := newEC2Client(ctx, profile, region)
			var items []Instance
			if err == nil {
				items, err = fetchInstances(ctx, client)
			}

			mw.Synchronize(func() {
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
				applyItems(items)
				setStatus(fmt.Sprintf("%d istanze — %s @ %s — %s",
					len(items), profile, region, time.Now().Format("15:04:05")))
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
			items, err := fetchInstances(ctx, client)
			cancel()
			if err != nil {
				mw.Synchronize(func() { setStatus("Errore durante l'aggiornamento: " + err.Error()) })
				return
			}

			idx := findInstance(items, inst.ID)
			var final string
			switch {
			case idx < 0:
				final = fmt.Sprintf("%s: istanza %q non più presente.", act.Label, inst.Name)
			case isStableState(items[idx].State):
				final = fmt.Sprintf("%s completato: %q è %s.", act.Label, inst.Name, items[idx].StateLabel())
			case time.Now().After(deadline):
				final = fmt.Sprintf("%s: %q è ancora %s dopo %v, aggiorna più tardi.",
					act.Label, inst.Name, items[idx].StateLabel(), pollMaxWait)
			}

			mw.Synchronize(func() {
				// Applica solo se l'utente non è passato ad altro profilo/regione.
				if activeClient == client && !refreshing {
					applyItems(items)
					if final == "" {
						setStatus(fmt.Sprintf("%s in corso: %q è %s...",
							act.Label, inst.Name, items[idx].StateLabel()))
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
		target := *inst // copia: model.items può cambiare nel frattempo
		msg := fmt.Sprintf("%s l'istanza %q (%s)?\n\nProfilo: %s\nRegione: %s",
			act.Label, target.Name, target.ID, activeProfile, activeRegion)
		if walk.MsgBox(mw, "Conferma", msg, walk.MsgBoxYesNo|walk.MsgBoxIconQuestion) != walk.DlgCmdYes {
			return
		}
		setStatus(fmt.Sprintf("Invio comando %s per %q...", act.Label, target.Name))

		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), apiTimeout)
			err := act.Run(ctx, client, target.ID)
			cancel()
			if err != nil {
				mw.Synchronize(func() { setStatus(fmt.Sprintf("Errore %s: %v", act.Label, err)) })
				return
			}
			mw.Synchronize(func() {
				setStatus(fmt.Sprintf("%s inviato per %q, attendo il nuovo stato...", act.Label, target.Name))
			})
			pollUntilStable(client, act, target)
		}()
	}

	// Quando cambia il profilo, preseleziona la sua regione (se configurata).
	onProfileChanged := func() {
		if profileCB == nil || regionCB == nil {
			return
		}
		pi := profileCB.CurrentIndex()
		if pi < 0 {
			return
		}
		if ri := regionIndex(regions, profileRegions[pi]); ri >= 0 {
			regionCB.SetCurrentIndex(ri)
		}
	}

	err := dcl.MainWindow{
		AssignTo: &mw,
		Title:    "EC2 Manager",
		MinSize:  dcl.Size{Width: 960, Height: 540},
		Layout:   dcl.VBox{},
		Children: []dcl.Widget{
			// toolbar
			dcl.Composite{
				Layout: dcl.HBox{MarginsZero: true},
				Children: []dcl.Widget{
					dcl.Label{Text: "Profilo:"},
					dcl.ComboBox{
						AssignTo:              &profileCB,
						Model:                 profiles,
						CurrentIndex:          0,
						OnCurrentIndexChanged: onProfileChanged,
					},
					dcl.Label{Text: "Regione:"},
					dcl.ComboBox{
						AssignTo:     &regionCB,
						Model:        regions,
						CurrentIndex: defaultRegionIdx,
					},
					dcl.PushButton{
						AssignTo:  &btnRefresh,
						Text:      "Aggiorna",
						OnClicked: doRefresh,
					},
					dcl.HSpacer{},
					dcl.PushButton{
						AssignTo:  &btnStart,
						Text:      "▶  Avvia",
						Enabled:   false,
						OnClicked: func() { doAction(actStart) },
					},
					dcl.PushButton{
						AssignTo:  &btnStop,
						Text:      "■  Ferma",
						Enabled:   false,
						OnClicked: func() { doAction(actStop) },
					},
					dcl.PushButton{
						AssignTo:  &btnReboot,
						Text:      "↺  Riavvia",
						Enabled:   false,
						OnClicked: func() { doAction(actReboot) },
					},
				},
			},
			// table
			dcl.TableView{
				AssignTo:         &tableView,
				AlternatingRowBG: true,
				ColumnsOrderable: true,
				Columns: []dcl.TableViewColumn{
					{Title: "Nome", Width: 200},
					{Title: "ID", Width: 150},
					{Title: "Tipo", Width: 100},
					{Title: "Stato", Width: 120},
					{Title: "IP Pubblico", Width: 120},
					{Title: "IP Privato", Width: 120},
					{Title: "Avviata", Width: 120},
				},
				Model:                 model,
				OnCurrentIndexChanged: updateButtons,
			},
		},
		StatusBarItems: []dcl.StatusBarItem{
			{
				AssignTo: &statusBar,
				Text:     "Seleziona profilo e regione, poi clicca Aggiorna.",
				Width:    800,
			},
		},
	}.Create()
	if err != nil {
		walk.MsgBox(nil, "EC2 Manager", "Impossibile creare la finestra: "+err.Error(), walk.MsgBoxIconError)
		return
	}
	mw.Run()
}
