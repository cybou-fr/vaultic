package main

import (
	"encoding/json"
	"errors"
	"testing"

	"fyne.io/fyne/v2/test"
)

func TestVaulticAppearancePersistsAndRollsBackOnFailure(t *testing.T) {
	test.NewTempApp(t)
	w := test.NewWindow(nil)
	t.Cleanup(w.Close)
	s := vaulticSettings{Profiles: []vaulticBackupProfile{{Name: "Docs"}}}
	calls := 0
	fail := false
	c := newVaulticAppearanceController(vaulticAppearanceHooks{
		Window: w, Settings: &s, Persist: func() error {
			calls++
			if fail {
				return errors.New("test persistence failure")
			}
			return nil
		},
	})
	if calls != 0 || c.Select.Selected != vaulticAppearanceChoice("dark") {
		t.Fatal("legacy settings should keep dark without a write")
	}
	c.Select.SetSelected(vaulticAppearanceChoice("light"))
	if calls != 1 || s.Appearance != "light" {
		t.Fatal("light choice not saved")
	}
	stored := vaulticSettingsForSave(s, nil, "", 0)
	data, err := json.Marshal(stored)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := vaulticDecodeSettings(data)
	if err != nil || decoded.Appearance != "light" {
		t.Fatalf("appearance lost across save/reload: %v %v", decoded.Appearance, err)
	}
	fail = true
	c.Select.SetSelected(vaulticAppearanceChoice("system"))
	if calls != 2 || s.Appearance != "light" || c.Select.Selected != vaulticAppearanceChoice("light") {
		t.Fatal("failed persistence did not restore the previous choice")
	}
}
