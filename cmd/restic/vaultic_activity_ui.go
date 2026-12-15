package main

import (
	"fmt"
	"reflect"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

// The activity page presents persisted outcomes independently of the session log.
// Filtering is read-only and never opens a repository.
func vaulticFilterActivity(records []vaulticRunRecord, status, query string) []vaulticRunRecord {
	terms := strings.Fields(strings.ToLower(query))
	out := make([]vaulticRunRecord, 0)
	for _, record := range records {
		if status != "" && record.Status != status {
			continue
		}
		haystack := strings.ToLower(strings.Join([]string{
			record.Profile, record.Repository, record.SnapshotID, record.Summary,
			vaulticStatusLabel(record.Status), vaulticTriggerLabel(record.Trigger),
			record.Started.Local().Format("2006-01-02 02/01/2006 15:04"),
		}, " "))
		match := true
		for _, term := range terms {
			if !strings.Contains(haystack, term) {
				match = false
				break
			}
		}
		if match {
			out = append(out, record)
		}
	}
	return out
}

type vaulticActivityController struct {
	description         *widget.Label
	Content             *container.Scroll
	history             *vaulticHistoryStore
	search              *widget.Entry
	status              *widget.Select
	count               *widget.Label
	list                *widget.List
	detail              *fyne.Container
	details             *container.Scroll
	filters, resultPane *fyne.Container
	records             []vaulticRunRecord
	visible             []vaulticRunRecord
	statuses            map[string]string
	selectedID          string
}

func newVaulticActivityController(history *vaulticHistoryStore) *vaulticActivityController {
	c := &vaulticActivityController{history: history}
	all := vaulticT("Tous les résultats")
	options := []string{all}
	c.statuses = map[string]string{all: ""}
	for _, status := range []string{vaulticStatusSuccess, vaulticStatusFailure, vaulticStatusInterrupted, vaulticStatusCancelled, vaulticStatusSkipped, vaulticStatusRunning} {
		label := vaulticStatusLabel(status)
		options = append(options, label)
		c.statuses[label] = status
	}
	c.search = widget.NewEntry()
	c.search.SetPlaceHolder(vaulticT("Profil, dépôt ou résultat"))
	c.status = widget.NewSelect(options, nil)
	c.status.PlaceHolder = all
	c.status.SetSelected(all)
	c.count = vaulticWrappedLabel("")
	c.detail = container.NewVBox(vaulticWrappedLabel(vaulticT("Sélectionnez une opération pour consulter son résultat.")))
	c.list = widget.NewList(
		func() int { return len(c.visible) },
		vaulticTimelineTemplate,
		func(id widget.ListItemID, obj fyne.CanvasObject) {
			if id < 0 || id >= len(c.visible) {
				return
			}
			r := c.visible[id]
			title, subtitle := vaulticActivityLines(r)
			vaulticSetTimelineLabels(obj, title, subtitle)
		},
	)
	c.list.OnSelected = func(id widget.ListItemID) {
		if id < 0 || id >= len(c.visible) {
			return
		}
		r := c.visible[id]
		c.selectedID = r.ID
		c.detail.Objects = []fyne.CanvasObject{vaulticHistoryRow(r, time.Local)}
		if r.Trigger != vaulticTriggerVerification {
			c.detail.Add(vaulticWrappedLabel(vaulticT("Profil") + " : " + r.Profile))
		}
		c.detail.Add(vaulticWrappedLabel(vaulticT("Dépôt de destination") + " : " + vaulticSafeLocation(r.Repository)))
		if r.Trigger == vaulticTriggerVerification {
			idLabel := vaulticWrappedLabel(vaulticT("Instantané") + " : " + r.SnapshotID)
			idLabel.Selectable = true
			c.detail.Add(idLabel)
		}
		if advice := vaulticActivityAdvice(r); advice != "" && advice != r.Summary {
			c.detail.Add(vaulticWrappedLabel(advice))
		}
		c.detail.Refresh()
		c.details.ScrollToTop()
	}
	c.list.OnUnselected = func(widget.ListItemID) { c.clearDetail() }
	c.search.OnChanged = func(string) { c.applyFilter() }
	c.status.OnChanged = func(string) { c.applyFilter() }
	c.details = container.NewVScroll(c.detail)
	c.details.SetMinSize(fyne.NewSize(0, 180))
	c.filters = container.NewBorder(nil, nil, nil, c.status, c.search)
	c.resultPane = container.NewBorder(nil, vaulticSurface(c.details), nil, nil, vaulticListViewport(c.list))
	c.description = vaulticWrappedLabel(vaulticT("Historique local des sauvegardes, de la conservation et des tests de restauration."))
	c.description.Importance = widget.LowImportance
	c.Content = container.NewVScroll(container.NewBorder(container.NewVBox(c.description, c.filters, c.count), nil, nil, nil, c.resultPane))
	c.Refresh()
	return c
}

func vaulticActivityLines(r vaulticRunRecord) (string, string) {
	title := vaulticStatusLabel(r.Status) + " · " + vaulticTriggerLabel(r.Trigger)
	context := r.Profile
	if context == "" {
		context = vaulticSafeLocation(r.Repository)
	}
	subtitle := vaulticFormatMoment(r.Started, time.Local)
	if context != "" {
		subtitle += " · " + context
	}
	return title, subtitle
}

// Advice depends only on recorded outcomes, not on guesses about the cause.
func vaulticActivityAdvice(r vaulticRunRecord) string {
	if r.Trigger == vaulticTriggerVerification {
		switch r.Status {
		case vaulticStatusSuccess:
			return vaulticT("Seul le fichier testé a été vérifié ; ce résultat ne garantit pas la restauration complète.")
		case vaulticStatusInterrupted:
			return vaulticT("Test interrompu : résultat inconnu. Un dossier temporaire peut subsister.")
		case vaulticStatusFailure:
			return vaulticT("Le test de restauration n'a pas abouti. Consultez le journal technique.")
		}
	}
	switch r.Status {
	case vaulticStatusFailure:
		return vaulticT("Consultez le détail et le journal technique, puis vérifiez l'accès au dépôt avant de réessayer.")
	case vaulticStatusInterrupted:
		return vaulticT("Le résultat est incertain. Vérifiez les instantanés du dépôt avant de relancer la sauvegarde.")
	case vaulticStatusSkipped:
		return vaulticT("Consultez la planification du profil et vérifiez les conditions de la prochaine exécution.")
	case vaulticStatusCancelled:
		return vaulticT("L'opération a été annulée. Vous pouvez la relancer lorsque vous êtes prêt.")
	default:
		return ""
	}
}

func (c *vaulticActivityController) clearDetail() {
	c.selectedID = ""
	c.detail.Objects = []fyne.CanvasObject{vaulticWrappedLabel(vaulticT("Sélectionnez une opération pour consulter son résultat."))}
	c.detail.Refresh()
	c.details.ScrollToTop()
}

func (c *vaulticActivityController) applyFilter() {
	c.visible = vaulticFilterActivity(c.records, c.statuses[c.status.Selected], c.search.Text)
	c.list.UnselectAll()
	c.clearDetail()
	c.list.Refresh()
	if len(c.visible) == 0 {
		c.resultPane.Hide()
	} else {
		c.resultPane.Show()
	}
	if len(c.records) == 0 && c.search.Text == "" && c.statuses[c.status.Selected] == "" {
		c.filters.Hide()
		c.description.Show()
	} else {
		c.filters.Show()
		c.description.Hide()
	}
	if len(c.records) == 0 {
		c.count.SetText(vaulticT("Aucune opération enregistrée."))
	} else if len(c.visible) == 0 {
		c.count.SetText(vaulticT("Aucune opération ne correspond aux filtres."))
	} else {
		c.count.SetText(fmt.Sprintf(vaulticT("Opérations affichées : %d / %d"), len(c.visible), len(c.records)))
	}
}

// A scheduler refresh must not discard the user's selection when nothing changed.
func (c *vaulticActivityController) Refresh() {
	records := c.history.Recent("", vaulticHistoryLimit)
	if reflect.DeepEqual(records, c.records) && c.count.Text != "" {
		return
	}
	selectedID := c.selectedID
	c.records = records
	c.applyFilter()
	// The row index can change when a job completes or another operation is
	// inserted. Restore selection by record ID, never by its previous index.
	if selectedID != "" {
		for i, record := range c.visible {
			if record.ID == selectedID {
				c.list.Select(i)
				break
			}
		}
	}
}
