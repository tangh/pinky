package gateway

import (
	"context"
	"net/url"
	"testing"

	"github.com/DIYgod/pinky/internal/demo"
	"github.com/DIYgod/pinky/internal/driver"
)

type shortcutPhone struct {
	*demo.Device
	handler string
	opened  string
}

func (d *shortcutPhone) LinkApp(context.Context, string) (driver.App, error) {
	return driver.App{ID: d.handler}, nil
}

func (d *shortcutPhone) OpenLink(_ context.Context, link string, _ driver.App) error {
	d.opened = link
	d.SetLocked(true)
	return nil
}

func TestLockWithShortcut(t *testing.T) {
	ctx := context.Background()
	name := "鎖屏 A&B + C"
	dev := &shortcutPhone{Device: demo.NewDevice("iphone", "iPhone", driver.IOS), handler: "com.other.app"}
	if err := lockWithShortcut(ctx, dev, name); err == nil || dev.opened != "" {
		t.Fatal("opened a shortcut through a different app")
	}
	dev.handler = "com.apple.shortcuts"
	if err := lockWithShortcut(ctx, dev, name); err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(dev.opened)
	if err != nil || u.Scheme != "shortcuts" || u.Host != "run-shortcut" || u.Query().Get("name") != name || len(u.Query()) != 1 {
		t.Fatalf("incorrect shortcut URL: %q", dev.opened)
	}
	dev.opened = ""
	if err := lockWithShortcut(ctx, dev, name); err != nil || dev.opened != "" {
		t.Fatal("an already locked phone should stay locked without running the shortcut again")
	}
}

type standbyPhone struct {
	unlockTestPhone
	stopped bool
}

func (d *standbyPhone) Stream(context.Context, driver.StreamOptions) (driver.Stream, error) {
	return &feedStream{ch: make(chan driver.Packet, 1)}, nil
}

func (d *standbyPhone) StopDisplayStream(context.Context) error {
	d.stopped = true
	return nil
}

type standbyProvider struct {
	*demo.Provider
	phone *standbyPhone
}

func (p standbyProvider) Open(context.Context, string) (driver.Device, error) {
	return p.phone, nil
}

func TestLockScreenStandbyAndReconnect(t *testing.T) {
	dev := &standbyPhone{unlockTestPhone: unlockTestPhone{Device: demo.NewDevice("iphone", "iPhone", driver.IOS)}}
	g, _ := newTestGateway(t, func(o *Options) {
		o.Providers = []driver.Provider{standbyProvider{demo.NewProvider(driver.IOS, dev.Device), dev}}
		o.UnattendedPIN = func(string) (string, error) { return demo.PIN, nil }
		o.LockShortcut = func(string) string { return "Lock" }
	})
	info := agent
	info.LocalMCP = true
	s := g.OpenSession(info)
	t.Cleanup(s.Close)
	ctx := context.Background()
	if res := s.Connect(ctx, ConnectRequest{Task: "Before standby", ReadOnly: true}); res.Status != StatusSettled {
		t.Fatalf("connect: %+v", res)
	}
	mirror, err := g.Stream(ctx, "iphone", driver.StreamOptions{})
	if err != nil {
		t.Fatal(err)
	}
	defer mirror.Close()
	if res := s.Release(ctx, ReleaseRequest{LockScreen: true}); res.Status != StatusSettled || !dev.stopped {
		t.Fatalf("release did not stop capture: %+v", res)
	}
	if view := g.Devices()[0]; !view.ScreenStandby || view.Status != DeviceLocked || view.Streaming {
		t.Fatalf("unexpected standby state: %+v", view)
	}
	if err := mirror.Err(); err != errScreenStandby {
		t.Fatalf("existing mirror did not end for standby: %v", err)
	}
	if stream, err := g.Stream(ctx, "iphone", driver.StreamOptions{}); err != errScreenStandby {
		if stream != nil {
			stream.Close()
		}
		t.Fatalf("standby mirror should not reopen: %v", err)
	}
	if res := s.Connect(ctx, ConnectRequest{Task: "After standby"}); res.Status != StatusSettled {
		t.Fatalf("reconnect: %+v", res)
	}
	if view := g.Devices()[0]; view.ScreenStandby || dev.attempts.Load() != 1 {
		t.Fatalf("reconnect did not leave standby: %+v", view)
	}
}
