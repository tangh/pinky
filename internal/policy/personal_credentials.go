package policy

// Passwords and one-time codes on phones without asking (personal).
// Upstream types them on a phone only while PhoneCredentials is on, asking
// the person in each app, and on a virtual one while VirtualCredentials is
// on. PersonalCredentials, a switch in Settings › Safety that only the
// person can turn on, lifts the rule on every phone and asks nobody:
// typing into password and one-time-code fields, and tapping an app's own
// passcode keypad. Reading codes is a separate switch, Hide codes from
// agents (codes.go).

// credentialsAllowedLocked reports whether the credentials rule is lifted
// outright for a phone. The caller holds e.mu.
func (e *Engine) credentialsAllowedLocked(virtual bool) bool {
	return e.file.PersonalCredentials || virtual && e.file.VirtualCredentials
}

// PersonalCredentials reports whether agents may type credentials on every
// phone without asking (File.PersonalCredentials).
func (e *Engine) PersonalCredentials() bool {
	e.mu.RLock()
	defer e.mu.RUnlock()
	return e.file.PersonalCredentials
}

// SetPersonalCredentials lets agents type credentials on every phone
// without asking, or not, and saves the rules file.
func (e *Engine) SetPersonalCredentials(on bool) error {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.syncLocked(&e.rulesDisk); err != nil {
		return err
	}
	if e.file.PersonalCredentials == on {
		return nil
	}
	e.file.PersonalCredentials = on
	return e.saveRulesLocked()
}
