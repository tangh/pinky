package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unicode"
)

// Serialize changes from different phone settings rows.
var plaintextPINMu sync.Mutex

// unattendedPIN reads a local plaintext file. Its contents never travel over MCP.
func unattendedPIN(path, deviceID string) (string, error) {
	pins, err := readPlaintextPINs(path)
	return pins[deviceID], err
}

const maxPlaintextPINFile = 64 * 1024

func readPlaintextPINs(path string) (map[string]string, error) {
	st, err := os.Lstat(path)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, errors.New("could not open unattended-unlock.json")
	}
	if !st.Mode().IsRegular() || st.Mode().Perm()&0077 != 0 || st.Size() > maxPlaintextPINFile {
		return nil, errors.New("unattended-unlock.json must be a small regular file readable only by its owner (chmod 600)")
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, errors.New("could not open unattended-unlock.json")
	}
	defer f.Close()
	var config struct {
		Passcodes map[string]string `json:"passcodes"`
		DeviceID  string            `json:"device_id"`
		Passcode  string            `json:"passcode"`
	}
	if err := json.NewDecoder(io.LimitReader(f, maxPlaintextPINFile)).Decode(&config); err != nil {
		return nil, errors.New("invalid unattended-unlock.json")
	}
	pins := config.Passcodes
	if pins == nil {
		// Read the original single-iPhone format until the next save.
		pins = map[string]string{config.DeviceID: config.Passcode}
	}
	for id, pin := range pins {
		if id == "" || !validPlaintextPIN(pin) {
			return nil, errors.New("invalid device ID or passcode in unattended-unlock.json")
		}
	}
	return pins, nil
}

func validPlaintextPIN(pin string) bool {
	return strings.TrimSpace(pin) != "" && !strings.ContainsFunc(pin, unicode.IsControl)
}

func savePlaintextPIN(path, id, pin string) error {
	if id == "" || !validPlaintextPIN(pin) {
		return errors.New("invalid device ID or passcode")
	}
	plaintextPINMu.Lock()
	defer plaintextPINMu.Unlock()
	pins, err := readPlaintextPINs(path)
	if err != nil {
		return err
	}
	pins[id] = pin
	return writePlaintextPINs(path, pins)
}

func removePlaintextPIN(path, id string) error {
	plaintextPINMu.Lock()
	defer plaintextPINMu.Unlock()
	pins, err := readPlaintextPINs(path)
	if err != nil || pins[id] == "" {
		return err
	}
	delete(pins, id)
	if len(pins) == 0 {
		return os.Remove(path)
	}
	return writePlaintextPINs(path, pins)
}

func writePlaintextPINs(path string, pins map[string]string) error {
	data, err := json.MarshalIndent(struct {
		Passcodes map[string]string `json:"passcodes"`
	}{pins}, "", "  ")
	if err != nil {
		return err
	}
	if len(data)+1 > maxPlaintextPINFile {
		return errors.New("unattended-unlock.json is too large")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".unattended-unlock-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if _, err := f.Write(append(data, '\n')); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}
