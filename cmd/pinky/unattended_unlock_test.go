package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestPlaintextPINFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unattended-unlock.json")
	if err := savePlaintextPIN(path, "iphone", "001234"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(path)
	if err != nil {
		t.Fatal(err)
	}
	if st.Mode().Perm() != 0600 {
		t.Fatalf("plaintext file permissions: %o", st.Mode().Perm())
	}
	if pin, err := unattendedPIN(path, "iphone"); err != nil || pin != "001234" {
		t.Fatal("the saved passcode did not round trip")
	}
	if err := removePlaintextPIN(path, "other"); err != nil {
		t.Fatal(err)
	}
	if pin, err := unattendedPIN(path, "iphone"); err != nil || pin == "" {
		t.Fatal("removing a different phone erased the configured passcode")
	}
	if err := removePlaintextPIN(path, "iphone"); err != nil {
		t.Fatal(err)
	}
	if pin, err := unattendedPIN(path, "iphone"); err != nil || pin != "" {
		t.Fatal("removed passcode still available")
	}
}

func TestPlaintextPINPreservesLegacyDevice(t *testing.T) {
	path := filepath.Join(t.TempDir(), "unattended-unlock.json")
	if err := os.WriteFile(path, []byte(`{"device_id":"first","passcode":"001234"}`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := savePlaintextPIN(path, "second", "004321"); err != nil {
		t.Fatal(err)
	}
	if pin, err := unattendedPIN(path, "first"); err != nil || pin != "001234" {
		t.Fatal("saving a second iPhone lost the legacy entry")
	}
	if pin, err := unattendedPIN(path, "second"); err != nil || pin != "004321" {
		t.Fatal("the second passcode did not round trip")
	}
	if err := removePlaintextPIN(path, "first"); err != nil {
		t.Fatal(err)
	}
	if pin, err := unattendedPIN(path, "second"); err != nil || pin != "004321" {
		t.Fatal("removing one iPhone changed the other entry")
	}
}
