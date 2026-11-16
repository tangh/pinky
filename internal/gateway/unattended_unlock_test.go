package gateway

import (
	"context"
	"errors"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/DIYgod/pinky/internal/demo"
	"github.com/DIYgod/pinky/internal/driver"
)

type unlockTestPhone struct {
	*demo.Device
	attempts atomic.Int32
	locks    atomic.Int32
	lockErr  error
}

func (d *unlockTestPhone) Unlock(ctx context.Context, pin string) error {
	d.attempts.Add(1)
	return d.Device.Unlock(ctx, pin)
}

func (d *unlockTestPhone) LinkApp(context.Context, string) (driver.App, error) {
	return driver.App{ID: "com.apple.shortcuts"}, nil
}

// OpenLink runs the lock shortcut.
func (d *unlockTestPhone) OpenLink(context.Context, string, driver.App) error {
	d.locks.Add(1)
	if d.lockErr != nil {
		return d.lockErr
	}
	d.SetLocked(true)
	return nil
}

type unlockTestProvider struct {
	*demo.Provider
	phone *unlockTestPhone
}

func (p unlockTestProvider) Open(context.Context, string) (driver.Device, error) {
	return p.phone, nil
}

func TestConnectUnattendedUnlock(t *testing.T) {
	for _, tc := range []struct {
		name     string
		pin      string
		local    bool
		readOnly bool
		scope    ScopeMode
		want     Status
		attempts int32
	}{
		{name: "local", pin: demo.PIN, local: true, want: StatusSettled, attempts: 1},
		{name: "wrong PIN", pin: "wrong", local: true, want: StatusLocked, attempts: 1},
		{name: "unconfigured", local: true, want: StatusLocked},
		{name: "remote", pin: demo.PIN, want: StatusLocked},
		{name: "read-only task", pin: demo.PIN, local: true, readOnly: true, want: StatusSettled, attempts: 1},
		{name: "read-only agent grant", pin: demo.PIN, local: true, scope: ScopeReadOnly, want: StatusLocked},
		{name: "watch-only agent grant", pin: demo.PIN, local: true, scope: ScopeWatchOnly, want: StatusLocked},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phone := &unlockTestPhone{Device: demo.NewDevice("iphone", "iPhone", driver.IOS)}
			phone.SetLocked(true)
			g, _ := newTestGateway(t, func(o *Options) {
				o.Providers = []driver.Provider{unlockTestProvider{demo.NewProvider(driver.IOS, phone.Device), phone}}
				o.UnattendedPIN = func(string) (string, error) { return tc.pin, nil }
				o.DefaultScope = Scope{Mode: tc.scope}
			})
			info := agent
			info.LocalMCP = tc.local
			s := g.OpenSession(info)
			t.Cleanup(s.Close)
			ctx := context.Background()
			req := ConnectRequest{Task: "Read Settings", ReadOnly: tc.readOnly}
			first := s.Connect(ctx, req)
			if first.Status != tc.want || first.Task == "" {
				t.Fatalf("first connect: %+v", first)
			}
			reconnect := func(want Status) {
				t.Helper()
				results := make(chan *Result, 2)
				for range 2 {
					go func() { results <- s.Connect(ctx, req) }()
				}
				for range 2 {
					if res := <-results; res.Status != want || res.Task != first.Task {
						t.Fatalf("reconnect: %+v", res)
					}
				}
			}
			reconnect(tc.want)
			if got := phone.attempts.Load(); got != tc.attempts {
				t.Fatalf("unlock attempts = %d, want %d", got, tc.attempts)
			}
			if tc.want != StatusSettled {
				return
			}
			if tc.readOnly {
				g.mu.Lock()
				readOnly := s.leases["iphone"].readOnly
				g.mu.Unlock()
				if !readOnly {
					t.Fatal("unlock removed the task's read-only restriction")
				}
			}
			phone.SetLocked(true)
			res := s.Observe(ctx, ObserveRequest{})
			if res.Status != StatusLocked || !strings.Contains(res.Message, "Repeat phone_connect") {
				t.Fatalf("locked mid-task: %+v", res)
			}
			reconnect(StatusSettled)
			if got := phone.attempts.Load(); got != 2 {
				t.Fatalf("unlock attempts after concurrent reconnect = %d, want 2", got)
			}
		})
	}
}

func TestReleaseWithScreenLock(t *testing.T) {
	for _, tc := range []struct {
		name           string
		lock           bool
		readOnly       bool
		scope          ScopeMode
		deviceReadOnly bool
		noShortcut     bool
		lockErr        error
		wantCalls      int32
		wantMessage    string
	}{
		{name: "normal release"},
		{name: "lock and release", lock: true, wantCalls: 1, wantMessage: "The phone was locked."},
		{name: "no lock shortcut", lock: true, noShortcut: true, wantMessage: "no lock shortcut is set"},
		{name: "failed lock still releases", lock: true, lockErr: errors.New("test failure"), wantCalls: 1, wantMessage: "Could not lock the phone"},
		{name: "read-only task", lock: true, readOnly: true, wantCalls: 1, wantMessage: "The phone was locked."},
		{name: "read-only agent grant", lock: true, scope: ScopeReadOnly, wantMessage: "granted scope is read_only"},
		{name: "watch-only agent grant", lock: true, scope: ScopeWatchOnly, wantMessage: "granted scope is watch_only"},
		{name: "read-only device", lock: true, deviceReadOnly: true, wantMessage: "read-only mode is enabled for this phone"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			phone := &unlockTestPhone{Device: demo.NewDevice("iphone", "iPhone", driver.IOS), lockErr: tc.lockErr}
			g, _ := newTestGateway(t, func(o *Options) {
				o.Providers = []driver.Provider{unlockTestProvider{demo.NewProvider(driver.IOS, phone.Device), phone}}
				o.DefaultScope = Scope{Mode: tc.scope}
				if !tc.noShortcut {
					o.LockShortcut = func(string) string { return "Lock" }
				}
			})
			info := agent
			info.LocalMCP = true
			s := g.OpenSession(info)
			t.Cleanup(s.Close)
			ctx := context.Background()
			if res := s.Connect(ctx, ConnectRequest{Task: "Test release", ReadOnly: tc.readOnly}); res.Status != StatusSettled {
				t.Fatalf("connect: %+v", res)
			}
			if tc.deviceReadOnly {
				if err := g.SetReadOnly("iphone", true); err != nil {
					t.Fatal(err)
				}
			}
			req := ReleaseRequest{LockScreen: tc.lock}
			res := s.Release(ctx, req)
			if res.Status != StatusSettled || !strings.Contains(res.Message, "Released") || !strings.Contains(res.Message, tc.wantMessage) {
				t.Fatalf("release: %+v", res)
			}
			if res := s.Release(ctx, req); res.Message != "Nothing to release." {
				t.Fatalf("repeated release: %+v", res)
			}
			if got := phone.locks.Load(); got != tc.wantCalls {
				t.Fatalf("lock calls = %d, want %d", got, tc.wantCalls)
			}
		})
	}
}
