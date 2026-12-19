package internal

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var ansiEscape = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func plainLines(view string) []string {
	return strings.Split(ansiEscape.ReplaceAllString(view, ""), "\n")
}

// The selected row is drawn as " > web-01 ..." and the others as "   web-02 ...";
// both must put each column at the same offset as the header, at every width.
func TestServerListColumnsLineUpWithTheHeaderForSelectedAndOtherRows(t *testing.T) {
	for _, width := range []int{80, 100, 140} {
		var view string
		for _, s := range ScreenshotScenes(width, 24) {
			if s.Name == "server-list" {
				view = s.View
			}
		}
		require.NotEmpty(t, view)

		lines := plainLines(view)
		var header string
		for _, l := range lines {
			if strings.Contains(l, "Name") && strings.Contains(l, "Status") {
				header = l
			}
		}
		require.NotEmpty(t, header, "header not found in:\n%s", strings.Join(lines, "\n"))
		nameCol := strings.Index(header, "Name")
		idCol := strings.Index(header, "ID")

		for _, srv := range demoServers {
			var row string
			for _, l := range lines {
				if strings.Contains(l, srv.ID) {
					row = l
				}
			}
			require.NotEmpty(t, row, "row for %s not found", srv.Name)
			assert.Equal(t, nameCol, strings.Index(row, srv.Name), "width %d: name column of %q", width, row)
			assert.Equal(t, idCol, strings.Index(row, srv.ID), "width %d: ID column of %q", width, row)
		}
	}
}

func TestResourceTypeSelectorEntriesLineUp(t *testing.T) {
	var view string
	for _, s := range ScreenshotScenes(100, 40) {
		if s.Name == "resource-type" {
			view = s.View
		}
	}
	lines := plainLines(view)
	var serverCol, switchCol = -1, -1
	for _, l := range lines {
		if strings.HasSuffix(strings.TrimRight(l, " "), "Server") {
			serverCol = strings.Index(l, "Server")
		}
		if strings.HasSuffix(strings.TrimRight(l, " "), "Switch") {
			switchCol = strings.Index(l, "Switch")
		}
	}
	require.NotEqual(t, -1, serverCol)
	assert.Equal(t, serverCol, switchCol, "unselected %q vs selected %q", "Server", "Switch")
}
