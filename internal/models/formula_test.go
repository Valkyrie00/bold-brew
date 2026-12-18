package models

import "testing"

// installed is ordered oldest first; the keg in use is the linked one.
func TestCurrentInstallUsesLinkedKeg(t *testing.T) {
	var f Formula
	// Shape taken from `brew info --installed --json=v2` (ffmpeg with an old keg kept)
	mustUnmarshal(t, `{"name":"ffmpeg","linked_keg":"9.1_1","installed":[
		{"version":"8.1","installed_on_request":false},
		{"version":"9.1_1","installed_on_request":true}]}`, &f)

	if got := f.CurrentInstall(); got == nil || got.Version != "9.1_1" {
		t.Fatalf("CurrentInstall() = %+v, want 9.1_1", got)
	}
	if pkg := NewPackageFromFormula(&f); !pkg.InstalledOnRequest {
		t.Error("InstalledOnRequest comes from the old keg, not the linked one")
	}

	f.LinkedKeg = "" // unlinked (e.g. keg-only): the newest
	if got := f.CurrentInstall(); got.Version != "9.1_1" {
		t.Errorf("CurrentInstall() without linked_keg = %s, want the newest 9.1_1", got.Version)
	}
	if (&Formula{}).CurrentInstall() != nil {
		t.Error("CurrentInstall() of a formula that is not installed must be nil")
	}
}

// The API's replacement fields are *_formula and *_cask.
func TestReplacementFieldsFromAPI(t *testing.T) {
	var f Formula
	var c Cask
	mustUnmarshal(t, `{"name":"aftman","deprecated":true,"deprecation_replacement_formula":"mise","disable_replacement_formula":"mise"}`, &f)
	mustUnmarshal(t, `{"token":"affinity-designer","disable_replacement_cask":"affinity"}`, &c)

	if f.DeprecationReplacementFormula != "mise" || f.DisableReplacementFormula != "mise" {
		t.Errorf("formula replacements = %q/%q, want mise", f.DeprecationReplacementFormula, f.DisableReplacementFormula)
	}
	if c.DisableReplacementCask != "affinity" {
		t.Errorf("cask replacement = %q, want affinity", c.DisableReplacementCask)
	}
}
