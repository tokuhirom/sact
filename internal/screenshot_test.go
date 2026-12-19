package internal

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestScreenshotScenesRenderDemoDataWithoutClient(t *testing.T) {
	scenes := ScreenshotScenes(100, 24)

	views := map[string]string{}
	for _, s := range scenes {
		views[s.Name] = s.View
	}

	assert.Contains(t, views["server-list"], "web-01")
	assert.Contains(t, views["server-list"], "demo-account")
	assert.Contains(t, views["search"], "Search: web (1/3)")
	assert.Contains(t, views["resource-type"], "Select Resource Type")
	assert.Contains(t, views["server-detail"], "203.0.113.10")
}
