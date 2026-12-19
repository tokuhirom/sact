package internal

import (
	"context"
	"strconv"
	"testing"

	monitoringsuite "github.com/sacloud/monitoring-suite-api-go"
	v1 "github.com/sacloud/monitoring-suite-api-go/apis/v1"
	msmock "github.com/sacloud/sakumock/monitoringsuite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newMonitoringMock starts an in-process sakumock Monitoring Suite server and
// points the SDK at it. HOME is moved so that a usacloud profile on the
// developer's machine can never send these requests to the real API.
func newMonitoringMock(t *testing.T) (*SakuraClient, *v1.Client) {
	t.Helper()
	srv := msmock.NewTestServer(msmock.Config{})
	t.Cleanup(srv.Close)

	t.Setenv("HOME", t.TempDir())
	t.Setenv("SAKURA_ENDPOINTS_MONITORING_SUITE", srv.TestURL())
	t.Setenv("SAKURA_ACCESS_TOKEN", "dummy")
	t.Setenv("SAKURA_ACCESS_TOKEN_SECRET", "dummy")

	c := &SakuraClient{zone: "tk1b"}
	api, err := c.getMonitoringClient()
	require.NoError(t, err)
	return c, api
}

func TestMonitoringStoragesAreListedFromTheAPI(t *testing.T) {
	c, api := newMonitoringMock(t)
	ctx := context.Background()

	_, err := monitoringsuite.NewLogsStorageOp(api).Create(ctx, monitoringsuite.LogStorageCreateParams{Name: "app-logs"})
	require.NoError(t, err)
	_, err = monitoringsuite.NewMetricsStorageOp(api).Create(ctx, monitoringsuite.MetricsStorageCreateParams{Name: "app-metrics"})
	require.NoError(t, err)
	_, err = monitoringsuite.NewTracesStorageOp(api).Create(ctx, monitoringsuite.TracesStorageCreateParams{Name: "app-traces"})
	require.NoError(t, err)

	logs, err := c.ListMonitoringLogStorages(ctx)
	require.NoError(t, err)
	require.Len(t, logs, 1)
	assert.Equal(t, "app-logs", logs[0].Title())

	metrics, err := c.ListMonitoringMetricsStorages(ctx)
	require.NoError(t, err)
	require.Len(t, metrics, 1)
	assert.Equal(t, "app-metrics", metrics[0].Title())

	traces, err := c.ListMonitoringTraceStorages(ctx)
	require.NoError(t, err)
	require.Len(t, traces, 1)
	assert.Equal(t, "app-traces", traces[0].Title())
}

func TestLogStorageDetailIncludesOnlyItsOwnRoutings(t *testing.T) {
	c, api := newMonitoringMock(t)
	ctx := context.Background()

	storageOp := monitoringsuite.NewLogsStorageOp(api)
	mine, err := storageOp.Create(ctx, monitoringsuite.LogStorageCreateParams{Name: "mine"})
	require.NoError(t, err)
	other, err := storageOp.Create(ctx, monitoringsuite.LogStorageCreateParams{Name: "other"})
	require.NoError(t, err)

	mineID := strconv.FormatInt(mine.ResourceID.Value, 10)
	otherID := strconv.FormatInt(other.ResourceID.Value, 10)
	routingOp := monitoringsuite.NewLogRoutingOp(api)
	for _, id := range []string{mineID, otherID} {
		_, err := routingOp.Create(ctx, monitoringsuite.LogsRoutingCreateParams{
			PublisherCode: "otel",
			Variant:       "logs",
			LogStorageID:  id,
		})
		require.NoError(t, err)
	}

	detail, err := c.GetMonitoringLogStorageDetail(ctx, mineID)
	require.NoError(t, err)
	assert.Equal(t, "mine", detail.Name.Value)
	require.Len(t, detail.Routings, 1)
	assert.Contains(t, detail.Routings[0].Description(), "LogStorage: "+mineID)
}
