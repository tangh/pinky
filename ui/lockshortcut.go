package ui

import (
	"strings"

	mg "github.com/egoist/mygo/ui"

	"github.com/DIYgod/pinky/cmd/pinky/locales"
	"github.com/DIYgod/pinky/internal/driver"
	"github.com/DIYgod/pinky/internal/gateway"
)

// canLockPhone offers Lock phone only for an iPhone with a saved shortcut.
func (a *app) canLockPhone(d gateway.DeviceView) bool {
	return a.opt.LockPhone != nil && d.Info.Platform == driver.IOS && !d.Info.Virtual &&
		d.Status != gateway.DeviceOffline && strings.TrimSpace(a.settings.LockShortcuts[d.Info.ID]) != ""
}

func (a *app) lockShortcutRow(c *mg.Context, id string) {
	drafts := a.set.lockShortcutDrafts
	if drafts == nil {
		drafts = make(map[string]string)
		a.set.lockShortcutDrafts = drafts
	}
	saved := a.settings.LockShortcuts[id]
	name, editing := drafts[id]
	if !editing {
		name = saved
	}
	label := locales.PersonalLockShortcut()
	groupRow(c, mg.Column(c).Gap(sp2), false).Children(func() {
		mg.Text(c, label).FontWeight(fwMedium)
		mg.Text(c, locales.PersonalLockShortcutDescription()).FontSize(fsSmall).TextColor(pal(c).ink2)
		mg.Row(c).Gap(sp2).Wrap().Children(func() {
			in := mg.TextInput(c.Key("lock-shortcut-"+id), &name).Label(label).Placeholder(locales.PersonalLockShortcutPlaceholder()).MaxWidth(300)
			value := strings.TrimSpace(name)
			save := button(c, locales.PersonalLockShortcutSave(), btnOpt{small: true}).Disabled(value == saved)
			if value == saved || (!save.Clicked() && !in.Submitted()) {
				drafts[id] = name
				return
			}
			if a.settings.LockShortcuts == nil {
				a.settings.LockShortcuts = make(map[string]string)
			}
			if value == "" {
				delete(a.settings.LockShortcuts, id)
			} else {
				a.settings.LockShortcuts[id] = value
			}
			delete(drafts, id)
			a.changed()
		})
	})
}
