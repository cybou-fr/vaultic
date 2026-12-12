package main

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"

	"github.com/restic/restic/internal/global"
	"github.com/restic/restic/internal/repository"
	"github.com/restic/restic/internal/restic"
	"github.com/restic/restic/internal/ui"
)

// vaulticFindSavedDepot returns the saved repository at a location. Local
// paths are compared after resolution, so the same folder written two ways is
// one repository.
func vaulticFindSavedDepot(depots []vaulticDepot, location string) (vaulticDepot, bool) {
	for _, depot := range depots {
		if depot.Location == location || vaulticResolvedRepository(depot.Location) == vaulticResolvedRepository(location) {
			return depot, true
		}
	}
	return vaulticDepot{}, false
}

// vaulticNormalizeAddress stores local paths in their portable form and
// leaves remote addresses untouched.
func vaulticNormalizeAddress(address string) string {
	if vaulticLocalRepository(address) {
		localPath := strings.TrimPrefix(address, "local:")
		if filepath.IsAbs(localPath) {
			return vaulticPortablePath(localPath)
		}
		return filepath.Clean(localPath)
	}
	return address
}

// vaulticSupportsSessionAuth reports whether a backend takes credentials that
// are typed for the session (and kept in memory only).
func vaulticSupportsSessionAuth(address string) bool {
	info, ok := vaulticBackendForAddress(address)
	if !ok {
		return false
	}
	switch info.Scheme {
	case "s3", "b2", "azure", "rest", "gs", "swift":
		return true
	}
	return false
}

// vaulticRepositoriesHooks connects the repository page to the application.
type vaulticRepositoriesHooks struct {
	Window fyne.Window
	// Persist saves depots and the active repository with the other settings.
	Persist       func(depots []vaulticDepot, active string) error
	Busy          func() bool
	Log           func(string)
	Status        func(string)
	UpdateActions func()
	// Run runs an engine operation through the single gate.
	Run func(title, repo, password string, opts vaulticRunOptions, fn func(context.Context, global.Options) error, finish func() error)
	// CancelRun stops the running operation.
	CancelRun func()
	// Activated runs after another repository became active, so views that
	// show its data can reset.
	Activated func()
	// Secrets is the operating system's credential store. Nil selects the
	// platform's own; tests pass a fake.
	Secrets vaulticSecretStore
}

// vaulticRepositoriesController owns the saved repositories, the active one,
// its session password and credentials, and the controls of the page.
type vaulticRepositoriesController struct {
	hooks    vaulticRepositoriesHooks
	settings *vaulticSettings
	active   string
	editing  string // location being edited, "" when adding

	Sessions *vaulticCloudSessions
	Password *widget.Entry
	Value    *widget.Label
	ListBox  *fyne.Container
	Setup    *vaulticStorageSetupUI

	Verify, EditAuth, ClearAuth *widget.Button
	// Remember keeps the active repository's password in the system store.
	Remember *widget.Check
	secrets  vaulticSecretStore
	syncing  bool

	rowButtons []*widget.Button
	repoHooks  vaulticRepositoryHooks
}

func newVaulticRepositoriesController(settings *vaulticSettings, hooks vaulticRepositoriesHooks) *vaulticRepositoriesController {
	c := &vaulticRepositoriesController{hooks: hooks, settings: settings, active: settings.Repository, Sessions: &vaulticCloudSessions{}}
	c.Value = widget.NewLabel(vaulticT("Aucun dépôt configuré"))
	c.Value.Wrapping = fyne.TextWrapWord
	c.updateLabel()
	c.Password = widget.NewPasswordEntry()
	c.Password.SetPlaceHolder(vaulticT("Mot de passe du dépôt — jamais enregistré dans Vaultic"))
	c.secrets = hooks.Secrets
	if c.secrets == nil {
		c.secrets = newVaulticSystemSecretStore()
	}
	c.Remember = widget.NewCheck(vaulticT("Mémoriser le mot de passe sur cet ordinateur (")+c.secrets.Name()+")", c.onRememberChanged)
	c.ListBox = container.NewVBox()

	c.Verify = widget.NewButton(vaulticT("Vérifier la connexion"), func() { c.Test(c.active, c.Password.Text, false) })
	c.EditAuth = widget.NewButtonWithIcon(vaulticT("Configurer l'accès du dépôt…"), theme.SettingsIcon(), c.editSessionAuth)
	c.ClearAuth = widget.NewButtonWithIcon(vaulticT("Effacer les identifiants de la session"), theme.DeleteIcon(), func() {
		if c.active == "" || hooks.Busy() {
			return
		}
		c.Sessions.forget(c.active)
		hooks.UpdateActions()
		dialog.ShowInformation(vaulticT("Identifiants effacés"), vaulticT("Les identifiants en mémoire ont été effacés pour ce dépôt. Les données restic et la configuration système ne sont pas modifiées."), hooks.Window)
	})
	c.repoHooks = vaulticRepositoryHooks{Connect: c.connectSaved, Edit: c.edit, Test: c.testSaved, Forget: c.forget}
	c.Setup = vaulticNewStorageSetupUI(vaulticStorageSetupHooks{
		Window: hooks.Window,
		Browse: func(set func(string)) {
			dialog.NewFolderOpen(func(uri fyne.ListableURI, err error) {
				if err != nil {
					dialog.ShowError(err, hooks.Window)
					return
				}
				if uri != nil {
					set(uri.Path())
				}
			}, hooks.Window).Show()
		},
		Submit:     c.submit,
		Cancel:     hooks.CancelRun,
		Wizard:     c.showCloudWizard,
		CancelEdit: func() { c.editing = ""; c.Setup.Reset() },
	})
	c.Setup.SetBusy(hooks.Busy())
	c.syncRemember()
	return c
}

// Active is the active repository address ("" when none).
func (c *vaulticRepositoriesController) Active() string { return c.active }

// Depots returns the saved repositories.
func (c *vaulticRepositoriesController) Depots() []vaulticDepot { return c.settings.Depots }

// Buttons lists the controls disabled while an operation runs.
func (c *vaulticRepositoriesController) Buttons() []*widget.Button {
	return []*widget.Button{c.Verify, c.EditAuth, c.ClearAuth}
}

func (c *vaulticRepositoriesController) updateLabel() {
	if value := strings.TrimSpace(c.active); value != "" {
		c.Value.SetText(vaulticSafeLocation(value))
	} else {
		c.Value.SetText(vaulticT("Aucun dépôt configuré"))
	}
}

// SetBusy follows the running state of the application.
func (c *vaulticRepositoriesController) SetBusy(on bool) {
	if on {
		c.Password.Disable()
	} else {
		c.Password.Enable()
	}
	c.Setup.SetBusy(on)
}

// UpdateState enables the controls for the active repository and state.
func (c *vaulticRepositoriesController) UpdateState(busy bool) {
	vaulticSetButtonEnabled(c.Verify, !busy && c.active != "")
	vaulticSetButtonEnabled(c.EditAuth, !busy && vaulticSupportsSessionAuth(c.active))
	vaulticSetButtonEnabled(c.ClearAuth, !busy && c.active != "" && c.Sessions.get(c.active).hasSecret())
	_, savedActive := c.savedDepot(c.active)
	if !busy && savedActive && c.secrets.Available() {
		c.Remember.Enable()
	} else {
		c.Remember.Disable()
	}
	for _, b := range c.rowButtons {
		vaulticSetButtonEnabled(b, !busy)
	}
}

// Wipe forgets every secret kept for the session (password, credentials).
func (c *vaulticRepositoriesController) Wipe() {
	c.Password.SetText("")
	c.Setup.pass.SetText("")
	c.Sessions.clearAll()
}

// Activate makes address the active repository with the given password.
func (c *vaulticRepositoriesController) Activate(address, password string) {
	c.active = address
	c.Password.SetText(password)
	c.updateLabel()
	c.syncRemember()
	if password == "" {
		c.LoadRemembered()
	}
	if c.hooks.Activated != nil {
		c.hooks.Activated()
	}
}

// Refresh redraws the list of saved repositories.
func (c *vaulticRepositoriesController) Refresh() {
	c.rowButtons = nil
	rows := make([]fyne.CanvasObject, 0, len(c.settings.Depots))
	for _, depot := range c.settings.Depots {
		row, buttons := vaulticRepositoryRow(depot, depot.Location == c.active, c.repoHooks)
		rows = append(rows, row)
		c.rowButtons = append(c.rowButtons, buttons...)
	}
	if len(rows) == 0 {
		rows = append(rows, vaulticWrappedLabel(vaulticT("Aucun dépôt enregistré. Ajoutez-en un ci-dessous.")))
	}
	c.ListBox.Objects = rows
	c.ListBox.Refresh()
	c.syncRemember()
	c.hooks.UpdateActions()
}

func (c *vaulticRepositoriesController) savedDepot(location string) (vaulticDepot, bool) {
	return vaulticFindSavedDepot(c.settings.Depots, location)
}

// recordProbe stores the outcome of a connection test (UI thread only).
func (c *vaulticRepositoriesController) recordProbe(location string, res vaulticProbeResult, observed string) error {
	depot, ok := c.savedDepot(location)
	if !ok || res.State == vaulticConnNotTested {
		return nil
	}
	next := vaulticRecordVerification(c.settings.Depots, depot.Location, res.State, time.Now())
	if res.State == vaulticConnConnected {
		id, err := vaulticBindResticID(depot.ResticID, observed)
		if err != nil {
			return err
		}
		for i := range next {
			if next[i].Location == depot.Location {
				next[i].ResticID = id
			}
		}
	}
	if err := c.hooks.Persist(next, c.active); err != nil {
		c.hooks.Log(vaulticT("Erreur d'enregistrement des préférences : ") + err.Error())
		return err
	}
	c.settings.Depots = next
	c.Refresh()
	return nil
}

// probe runs on the worker goroutine; the detail text is redacted because it
// may quote engine errors.
func (c *vaulticRepositoriesController) probe(ctx context.Context, g global.Options, location, expected string) (vaulticProbeResult, string) {
	// The probe can return before a backend stops. Use a buffered channel,
	// not a shared string written by the detached worker.
	observed := make(chan string, 1)
	g.ValidateRepositoryID = func(actual string) error {
		id, err := vaulticBindResticID(expected, actual)
		if err == nil {
			select {
			case observed <- id:
			default:
			}
		}
		return err
	}
	res := vaulticProbeRedacted(ctx, g, vaulticProbeTimeout, c.Sessions.get(location), vaulticVerifyDepot)
	if res.State == vaulticConnConnected {
		select {
		case id := <-observed:
			return res, id
		default:
			return vaulticClassifyProbe(errors.New(vaulticT("Identifiant du dépôt restic invalide.")), true), ""
		}
	}
	return res, ""
}

// Test checks a repository without changing it. Without a password it can
// only prove reachability, never a successful connection.
func (c *vaulticRepositoriesController) Test(location, password string, fromForm bool) {
	if c.hooks.Busy() {
		return
	}
	if fromForm {
		c.Setup.SetState(vaulticProbeResult{State: vaulticConnTesting})
	}
	depot, known := c.savedDepot(location)
	var res vaulticProbeResult
	var observed string
	c.hooks.Run(vaulticT("Test de la connexion"), location, password, vaulticRunOptions{AllowNoPassword: true, Inline: true}, func(ctx context.Context, g global.Options) error {
		res, observed = c.probe(ctx, g, location, depot.ResticID)
		if !known {
			c.Sessions.forget(location)
		}
		if res.State != vaulticConnConnected && res.State != vaulticConnReachable {
			final := res
			fyne.Do(func() {
				if fromForm {
					c.Setup.SetState(final)
				}
				_ = c.recordProbe(location, final, "")
			})
		}
		switch res.State {
		case vaulticConnConnected, vaulticConnReachable:
			return nil
		case vaulticConnNotTested:
			return context.Canceled
		}
		return errors.New(res.State.Label() + " — " + res.Detail)
	}, func() error {
		if err := c.recordProbe(location, res, observed); err != nil {
			if fromForm {
				c.Setup.SetState(vaulticClassifyProbe(err, password != ""))
			}
			return err
		}
		if fromForm {
			c.Setup.SetState(res)
		}
		return nil
	})
}

func (c *vaulticRepositoriesController) connectNew(setup vaulticStorageSetup, create bool) {
	w := c.hooks.Window
	name, address := setup.Name, vaulticNormalizeAddress(setup.Address)
	if _, exists := c.savedDepot(address); exists {
		dialog.ShowInformation(vaulticT("Dépôt déjà enregistré"), vaulticT("Utilisez un nom et un emplacement différents, ou sélectionnez le dépôt enregistré."), w)
		return
	}
	for _, depot := range c.settings.Depots {
		if strings.EqualFold(depot.Name, name) {
			dialog.ShowInformation(vaulticT("Dépôt déjà enregistré"), vaulticT("Utilisez un nom et un emplacement différents, ou sélectionnez le dépôt enregistré."), w)
			return
		}
	}
	if setup.Auth.hasValues() {
		if err := c.Sessions.set(address, setup.Auth); err != nil {
			dialog.ShowError(err, w)
			return
		}
	}
	id, err := vaulticNewIdentity()
	if err != nil {
		dialog.ShowError(err, w)
		return
	}
	password := setup.Password
	title := vaulticT("Connexion au dépôt")
	if create {
		title = vaulticT("Création du dépôt")
	}
	c.Setup.SetState(vaulticProbeResult{State: vaulticConnTesting})
	var outcome vaulticProbeResult
	var nativeID string
	c.hooks.Run(title, address, password, vaulticRunOptions{Create: create, Inline: true}, func(ctx context.Context, g global.Options) error {
		var err error
		if create {
			createCtx, stop := context.WithTimeout(ctx, 2*vaulticProbeTimeout)
			defer stop()
			printer := ui.NewProgressPrinter(g.JSON, g.Verbosity, g.Term)
			var repo *repository.Repository
			repo, err = global.CreateRepository(createCtx, g, restic.StableRepoVersion, nil, printer)
			if err == nil {
				nativeID = repo.Config().ID
				err = repo.Close()
			}
			if ctx.Err() == nil && createCtx.Err() != nil {
				err = createCtx.Err()
			}
			outcome = vaulticClassifyProbe(err, true)
			if err == nil {
				outcome.Detail = vaulticT("Nouveau dépôt créé et ouvert.")
			}
		} else {
			outcome, nativeID = c.probe(ctx, g, address, "")
			switch outcome.State {
			case vaulticConnConnected:
			case vaulticConnNotTested:
				err = context.Canceled
			default:
				err = errors.New(outcome.State.Label() + " — " + outcome.Detail)
			}
		}
		if err == nil && !vaulticValidResticID(nativeID) {
			err = errors.New(vaulticT("Identifiant du dépôt restic invalide."))
			outcome = vaulticClassifyProbe(err, true)
		}
		if err != nil {
			c.Sessions.forget(address)
		}
		outcome.Detail = vaulticRedactCloudSecrets(vaulticRedactOperation(password), setup.Auth)(outcome.Detail)
		final := outcome
		fyne.Do(func() { c.Setup.SetState(final) })
		return err
	}, func() error {
		depots := append(append([]vaulticDepot(nil), c.settings.Depots...), vaulticDepot{
			ID: id, Name: name, Location: address, ResticID: nativeID,
			LastVerified: time.Now().UTC().Format(time.RFC3339), LastVerifiedState: vaulticConnConnected.Key(),
		})
		if err := c.hooks.Persist(depots, address); err != nil {
			return err
		}
		c.settings.Depots = depots
		c.Activate(address, password)
		c.Refresh()
		final := outcome
		c.Setup.Reset()
		c.Setup.SetState(final)
		return nil
	})
}

func (c *vaulticRepositoriesController) saveEdited(setup vaulticStorageSetup) {
	w := c.hooks.Window
	old, address := c.editing, vaulticNormalizeAddress(setup.Address)
	updated, err := vaulticEditSavedDepot(c.settings.Depots, old, setup.Name, address)
	if err != nil {
		dialog.ShowError(err, w)
		return
	}
	active := c.active
	if active == old {
		active = address
	}
	if err := c.hooks.Persist(updated, active); err != nil {
		dialog.ShowError(err, w)
		return
	}
	c.settings.Depots = updated
	if old != address {
		c.Sessions.forget(old)
		if setup.Auth.hasValues() {
			if err := c.Sessions.set(address, setup.Auth); err != nil {
				dialog.ShowError(err, w)
			}
		}
		if c.active == old {
			c.Activate(address, "")
		}
	}
	c.editing = ""
	c.Setup.Reset()
	c.Refresh()
	c.hooks.Log(vaulticT("Dépôt modifié dans Vaultic : ") + setup.Name + vaulticT(" (aucune donnée distante modifiée)."))
}

func (c *vaulticRepositoriesController) submit(setup vaulticStorageSetup, action string) {
	if c.hooks.Busy() {
		return
	}
	switch action {
	case vaulticActionTest:
		address := vaulticNormalizeAddress(setup.Address)
		if setup.Auth.hasValues() {
			if err := c.Sessions.set(address, setup.Auth); err != nil {
				dialog.ShowError(err, c.hooks.Window)
				return
			}
		}
		c.Test(address, setup.Password, true)
	case vaulticActionSave:
		c.saveEdited(setup)
	default:
		c.connectNew(setup, action == vaulticActionCreate)
	}
}

func (c *vaulticRepositoriesController) showCloudWizard(scheme string) {
	if c.hooks.Busy() {
		return
	}
	vaulticShowCloudWizard(c.hooks.Window, scheme, func(setup vaulticCloudSetup, create bool) error {
		if c.hooks.Busy() {
			return errors.New(vaulticT("Une opération est déjà en cours."))
		}
		if _, exists := c.savedDepot(setup.Address); exists {
			return errors.New(vaulticT("Ce nom ou emplacement est déjà enregistré dans Vaultic."))
		}
		c.connectNew(vaulticStorageSetup{Name: setup.Name, Address: setup.Address, Password: setup.Password, Auth: setup.Auth}, create)
		return nil
	})
}

func (c *vaulticRepositoriesController) editSessionAuth() {
	w := c.hooks.Window
	if c.hooks.Busy() || c.active == "" {
		return
	}
	info, ok := vaulticBackendForAddress(c.active)
	if !ok {
		return
	}
	vaulticShowCloudSessionWizard(w, info.Scheme, func(auth vaulticCloudAuth) error {
		if c.hooks.Busy() {
			return errors.New(vaulticT("Une opération est déjà en cours."))
		}
		if err := c.Sessions.set(c.active, auth); err != nil {
			return err
		}
		c.hooks.UpdateActions()
		if c.Password.Text != "" {
			c.Test(c.active, c.Password.Text, false)
		} else {
			dialog.ShowInformation(vaulticT("Mot de passe requis"), vaulticT("Identifiants configurés pour cette session. Saisissez le mot de passe restic du dépôt puis utilisez « Vérifier la connexion »."), w)
		}
		return nil
	})
}

func (c *vaulticRepositoriesController) connectSaved(depot vaulticDepot) {
	if c.hooks.Busy() {
		return
	}
	if depot.Location == c.active && c.Password.Text != "" {
		c.Test(depot.Location, c.Password.Text, false)
		return
	}
	if depot.Location != c.active {
		if err := c.hooks.Persist(c.settings.Depots, depot.Location); err != nil {
			dialog.ShowError(err, c.hooks.Window)
			return
		}
		c.Activate(depot.Location, "")
	}
	c.Refresh()
	c.hooks.Status(vaulticT("Dépôt « ") + depot.Name + vaulticT(" » sélectionné — saisissez son mot de passe puis vérifiez la connexion."))
	c.hooks.Window.Canvas().Focus(c.Password)
}

func (c *vaulticRepositoriesController) edit(depot vaulticDepot) {
	if c.hooks.Busy() {
		return
	}
	if err := c.Setup.Edit(depot.Name, depot.Location); err != nil {
		dialog.ShowError(err, c.hooks.Window)
		return
	}
	c.editing = depot.Location
}

func (c *vaulticRepositoriesController) testSaved(depot vaulticDepot) {
	if c.hooks.Busy() {
		return
	}
	password := ""
	if depot.Location == c.active {
		password = c.Password.Text
	}
	c.Test(depot.Location, password, false)
}

func (c *vaulticRepositoriesController) forget(depot vaulticDepot) {
	w := c.hooks.Window
	location, name := depot.Location, depot.Name
	dialog.ShowConfirm(vaulticT("Oublier le dépôt"),
		vaulticT("Retirer « ")+name+vaulticT(" » de la liste Vaultic ?\n\nAucun fichier de sauvegarde ni instantané ne sera supprimé, ni localement ni à distance. Vous pourrez reconnecter le dépôt plus tard."),
		func(ok bool) {
			if !ok || c.hooks.Busy() {
				return
			}
			next, active, err := vaulticForgetSavedDepot(c.settings.Depots, c.active, location)
			if err != nil {
				dialog.ShowError(err, w)
				return
			}
			// Do not discard the only configuration reference to a credential
			// that the operating system refused to remove.
			if current, ok := c.savedDepot(location); ok && current.RememberPassword {
				if err := c.secrets.Delete(vaulticSecretKey(location)); err != nil {
					c.hooks.Log(vaulticT("Mot de passe mémorisé non effacé : ") + err.Error())
					dialog.ShowError(err, w)
					return
				}
			}
			if err := c.hooks.Persist(next, active); err != nil {
				dialog.ShowError(err, w)
				return
			}
			c.settings.Depots = next
			c.Sessions.forget(location)
			if c.active == location {
				c.Activate(active, "")
			}
			if c.editing == location {
				c.editing = ""
				c.Setup.Reset()
			}
			c.Refresh()
			c.hooks.Log(vaulticT("Dépôt retiré de la liste Vaultic : ") + name + vaulticT(" (sauvegardes non supprimées)."))
		}, w)
}
