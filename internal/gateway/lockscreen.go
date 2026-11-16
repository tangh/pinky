package gateway

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/DIYgod/pinky/internal/driver"
)

var errScreenStandby = errors.New("the phone's screen is on standby")

var errNoLockShortcut = errors.New("no lock shortcut is set for this iPhone in Settings › Phones")

// LockScreen is the desktop's explicit lock action.
func (g *Gateway) LockScreen(id string) error {
	d, err := g.device(id)
	if err != nil {
		return err
	}
	d.act.Lock()
	defer d.act.Unlock()
	return g.lockScreen(g.ctx, d)
}

// lockOnRelease locks the task's phone for phone_release and returns the
// note for the agent. The task still ends when locking fails.
func (g *Gateway) lockOnRelease(ctx context.Context, s *Session, l *lease) string {
	d := l.dev
	d.act.Lock()
	defer d.act.Unlock()
	g.mu.Lock()
	holdsLease := d.lease == l && !l.ended
	g.mu.Unlock()
	scope := g.scopeOf(s).Mode
	switch {
	case !holdsLease:
		return "Screen lock skipped: this task no longer holds the phone."
	case scope == ScopeReadOnly || scope == ScopeWatchOnly:
		return fmt.Sprintf("Screen lock skipped: the agent's granted scope is %s.", scope)
	case g.policy.ReadOnly(d.id):
		return "Screen lock skipped: read-only mode is enabled for this phone."
	}
	if blocked := g.gateCall(l, "", true, true); blocked != nil {
		return "The phone was not locked: " + blocked.Message
	}
	lockCtx, cancel := g.callCtx(ctx, l)
	defer cancel()
	g.mu.Lock()
	canLock := d.lease == l && !l.ended && !d.person
	if canLock {
		d.inflight = cancel
	}
	g.mu.Unlock()
	if !canLock {
		return "The phone was not locked because control changed."
	}
	defer func() {
		g.mu.Lock()
		d.inflight = nil
		g.mu.Unlock()
	}()
	if err := g.lockScreen(lockCtx, d); err != nil {
		return fmt.Sprintf("Could not lock the phone: %v.", err)
	}
	return "The phone was locked."
}

// lockScreen runs the iPhone's configured lock shortcut, with the device's
// action lock held.
func (g *Gateway) lockScreen(ctx context.Context, d *device) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	g.mu.Lock()
	iphone := d.info.Platform == driver.IOS && !d.info.Virtual
	g.mu.Unlock()
	name := g.lockShortcutName(d.id, iphone)
	if name == "" {
		return errNoLockShortcut
	}
	g.mu.Lock()
	dev, online := d.dev, d.online
	if !online || dev == nil {
		g.mu.Unlock()
		return driver.ErrOffline
	}
	g.inputLocked(d)
	g.pauseVideoLocked(d)
	g.mu.Unlock()

	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	if err := lockWithShortcut(ctx, dev, name); err != nil {
		return err
	}
	stopper, ok := dev.(driver.DisplayStreamStopper)
	if !ok {
		g.checkLock(ctx, d)
		return nil
	}
	g.mu.Lock()
	if !sameDevice(d.dev, dev) {
		g.mu.Unlock()
		return driver.ErrOffline
	}
	d.screenStandby = true
	d.locked = true
	d.wokeAt = time.Time{}
	g.hubMu.Lock()
	if g.standbyHubs == nil {
		g.standbyHubs = make(map[string]bool)
	}
	g.standbyHubs[d.id] = true
	g.hubMu.Unlock()
	g.mu.Unlock()
	g.stopHub(hubKey(d.id, false), errScreenStandby)
	g.emit(Event{Kind: EventDevices, DeviceID: d.id})
	g.emit(Event{Kind: EventNeeds, DeviceID: d.id})

	stopCtx, stop := context.WithTimeout(g.ctx, 5*time.Second)
	defer stop()
	if err := stopper.StopDisplayStream(stopCtx); err != nil {
		return fmt.Errorf("screen lock succeeded, but stopping the display stream failed: %w", err)
	}
	return nil
}

func (g *Gateway) lockShortcutName(id string, iphone bool) string {
	if !iphone || g.opt.LockShortcut == nil {
		return ""
	}
	return strings.TrimSpace(g.opt.LockShortcut(id))
}

// The local setting supplies a name only. The action always opens Apple's
// Shortcuts app and never takes a URL or shortcut name from an MCP caller.
func lockWithShortcut(ctx context.Context, dev driver.Device, name string) error {
	linker, ok := dev.(driver.LinkOpener)
	if !ok {
		return driver.ErrUnsupported
	}
	reporter, ok := dev.(driver.LockReporter)
	if !ok {
		return driver.ErrUnsupported
	}
	locked, err := reporter.Locked(ctx)
	if err != nil || locked {
		return err
	}
	query := url.Values{"name": {name}}.Encode()
	link := (&url.URL{Scheme: "shortcuts", Host: "run-shortcut", RawQuery: strings.ReplaceAll(query, "+", "%20")}).String()
	app, err := linker.LinkApp(ctx, link)
	if err != nil {
		return fmt.Errorf("find Shortcuts on the iPhone: %w", err)
	}
	if app.ID != "com.apple.shortcuts" {
		return errors.New("Apple Shortcuts is not the handler for the shortcut URL")
	}
	if err := linker.OpenLink(ctx, link, app); err != nil {
		return fmt.Errorf("run lock shortcut: %w", err)
	}
	ticker := time.NewTicker(200 * time.Millisecond)
	defer ticker.Stop()
	for {
		if locked, err := reporter.Locked(ctx); err == nil && locked {
			return nil
		}
		select {
		case <-ctx.Done():
			return errors.New("the iPhone did not report a lock after running the shortcut; check its name and any prompt in Shortcuts")
		case <-ticker.C:
		}
	}
}
