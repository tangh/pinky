package policy

import (
	"path/filepath"
	"testing"

	"github.com/DIYgod/pinky/internal/screen"
)

// TestPersonalPhoneCredentials: PersonalCredentials lifts the credentials rule on real
// phones too, off by default, and survives a restart.
func TestPersonalPhoneCredentials(t *testing.T) {
	dir := t.TempDir()
	rules, apps := filepath.Join(dir, "rules.yaml"), filepath.Join(dir, "apps.yaml")
	e, err := Load(rules, apps)
	if err != nil {
		t.Fatal(err)
	}
	app := screen.App{ID: "com.example.shop", Name: "Shop"}
	pw := Input{Op: OpType, App: app, Text: "hunter2", Target: &screen.Element{Role: screen.RoleInput, States: []string{screen.StatePassword}}}
	otp := Input{Op: OpType, App: app, Text: "123456", Target: &screen.Element{Role: screen.RoleInput, Label: "Verification code"}}
	refused := func(in Input) bool { return e.Evaluate(in).Rule == RuleCredentials }

	if e.PersonalCredentials() || e.CredentialTypingAllowed(false) {
		t.Fatal("on by default")
	}
	if !refused(pw) || !refused(otp) {
		t.Fatal("credentials typed on a phone with the switch off")
	}
	if err := e.SetPersonalCredentials(true); err != nil {
		t.Fatal(err)
	}
	if refused(pw) || refused(otp) || !e.CredentialTypingAllowed(false) {
		t.Fatal("credentials refused on a phone with the switch on")
	}
	if e.VirtualCredentials() || !e.CredentialTypingAllowed(true) {
		t.Fatal("the switch should cover virtual phones without turning on VirtualCredentials")
	}

	e2, err := Load(rules, apps)
	if err != nil {
		t.Fatal(err)
	}
	if !e2.PersonalCredentials() {
		t.Fatal("the switch was not saved")
	}
	if err := e2.SetPersonalCredentials(false); err != nil {
		t.Fatal(err)
	}
	if e2.Evaluate(pw).Rule != RuleCredentials {
		t.Fatal("credentials typed after the switch was turned off")
	}
}
