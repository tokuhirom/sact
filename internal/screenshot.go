package internal

import (
	tea "github.com/charmbracelet/bubbletea"
)

// ScreenshotScene is one rendered screen of the TUI, built from demo data.
// It is used by cmd/sact-screenshot to produce the images in the README.
type ScreenshotScene struct {
	// Name is used as the base of the output file name.
	Name string
	// View is the ANSI-colored output of model.View().
	View string
}

// demoServers is the fixed data shown in screenshots. It never touches the
// Sakura Cloud API, so screenshots can be regenerated without credentials
// and never leak real resource names.
var demoServers = []Server{
	{ID: "113600000001", Name: "web-01", InstanceStatus: "UP", Zone: "tk1b"},
	{ID: "113600000002", Name: "web-02", InstanceStatus: "UP", Zone: "tk1b"},
	{ID: "113600000003", Name: "api-01", InstanceStatus: "UP", Zone: "tk1b"},
	{ID: "113600000004", Name: "api-02", InstanceStatus: "DOWN", Zone: "tk1b"},
	{ID: "113600000005", Name: "batch-worker", InstanceStatus: "UP", Zone: "tk1b"},
	{ID: "113600000006", Name: "db-replica", InstanceStatus: "MIGRATING", Zone: "tk1b"},
	{ID: "113600000007", Name: "bastion", InstanceStatus: "UP", Zone: "tk1b"},
	{ID: "113600000008", Name: "staging-web", InstanceStatus: "DOWN", Zone: "tk1b"},
}

var demoServerDetail = &ServerDetail{
	Server:          demoServers[0],
	Description:     "Frontend web server",
	Tags:            []string{"web", "production"},
	CPU:             4,
	MemoryGB:        8,
	InterfaceCount:  2,
	Disks:           []DiskInfo{{Name: "web-01-disk", SizeGB: 100}},
	IPAddresses:     []string{"203.0.113.10"},
	UserIPAddresses: []string{"192.168.0.10"},
	CreatedAt:       "2025-04-01 10:00:00",
}

// ScreenshotScenes drives the real model with demo data and key presses and
// returns the screens worth showing in the README. Commands returned by
// Update are deliberately discarded: they would call the API, and the
// results they would produce are injected as messages instead.
func ScreenshotScenes(width, height int) []ScreenshotScene {
	m := InitialModel(nil, "tk1b")
	m = step(m, tea.WindowSizeMsg{Width: width, Height: height})
	m = step(m, authStatusLoadedMsg{accountName: "demo-account"})
	m = step(m, serversLoadedMsg{servers: demoServers})

	var scenes []ScreenshotScene
	scenes = append(scenes, ScreenshotScene{Name: "server-list", View: m.View()})

	// Search: "/web" then Enter.
	s := step(m, keyRunes("/"))
	for _, r := range "web" {
		s = step(s, keyRunes(string(r)))
	}
	s = step(s, tea.KeyMsg{Type: tea.KeyEnter})
	scenes = append(scenes, ScreenshotScene{Name: "search", View: s.View()})

	// Resource type selector.
	t := step(m, keyRunes("t"))
	t = step(t, keyRunes("j"))
	scenes = append(scenes, ScreenshotScene{Name: "resource-type", View: t.View()})

	// Server detail: Enter on the first server, then the loaded detail.
	d := step(m, tea.KeyMsg{Type: tea.KeyEnter})
	d = step(d, serverDetailLoadedMsg{detail: demoServerDetail})
	scenes = append(scenes, ScreenshotScene{Name: "server-detail", View: d.View()})

	return scenes
}

func step(m model, msg tea.Msg) model {
	updated, _ := m.Update(msg)
	return updated.(model)
}

func keyRunes(s string) tea.KeyMsg {
	return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)}
}
