package internal

import (
	"context"
	"testing"

	"github.com/google/uuid"
	apprun "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated"
	"github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/cluster"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	ardmock "github.com/sacloud/sakumock/apprundedicated"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newAppRunMock starts an in-process sakumock AppRun Dedicated server and
// points the SDK at it. HOME is moved so that a usacloud profile on the
// developer's machine can never send these requests to the real API.
func newAppRunMock(t *testing.T) (*SakuraClient, *v1.Client) {
	t.Helper()
	srv := ardmock.NewTestServer(ardmock.Config{})
	t.Cleanup(srv.Close)

	t.Setenv("HOME", t.TempDir())
	t.Setenv("SAKURA_ENDPOINTS_APPRUN_DEDICATED", srv.TestURL())
	t.Setenv("SAKURA_ACCESS_TOKEN", "dummy")
	t.Setenv("SAKURA_ACCESS_TOKEN_SECRET", "dummy")

	c := &SakuraClient{zone: "tk1b"}
	api, err := c.GetAppRunClient()
	require.NoError(t, err)
	return c, api
}

func createAppRunCluster(t *testing.T, api *v1.Client, name string) string {
	t.Helper()
	id, err := apprun.NewClusterOp(api).Create(context.Background(), cluster.CreateParams{
		Name:               name,
		ServicePrincipalID: "123456789012",
		Ports: []v1.ClusterLoadBalancerPort{
			{Port: 443, Protocol: v1.ClusterLoadBalancerPortProtocolHTTPS},
		},
	})
	require.NoError(t, err)
	return uuid.UUID(id.ClusterID).String()
}

func TestAppRunClustersAreListedAndReadFromTheAPI(t *testing.T) {
	c, api := newAppRunMock(t)
	ctx := context.Background()
	id := createAppRunCluster(t, api, "demo-cluster")

	clusters, err := c.ListAppRunClusters(ctx)
	require.NoError(t, err)
	require.Len(t, clusters, 1)
	assert.Equal(t, id, clusters[0].ID)
	assert.Equal(t, "demo-cluster", clusters[0].Name)
	assert.NotEmpty(t, clusters[0].CreatedAt)

	detail, err := c.GetAppRunClusterDetail(ctx, id)
	require.NoError(t, err)
	assert.Equal(t, "demo-cluster", detail.Name)
	assert.Equal(t, "123456789012", detail.ServicePrincipal)
	assert.Equal(t, []AppRunPort{{Port: 443, Protocol: "https"}}, detail.Ports)
	assert.Empty(t, detail.AutoScalingGroups)
}

func TestAppRunApplicationsAreListedOnlyForTheirCluster(t *testing.T) {
	c, api := newAppRunMock(t)
	ctx := context.Background()
	mine := createAppRunCluster(t, api, "mine")
	other := createAppRunCluster(t, api, "other")

	appOp := apprun.NewApplicationOp(api)
	for _, tc := range []struct{ name, clusterID string }{
		{"web", mine},
		{"worker", mine},
		{"elsewhere", other},
	} {
		_, err := appOp.Create(ctx, tc.name, v1.ClusterID(uuid.MustParse(tc.clusterID)))
		require.NoError(t, err)
	}

	apps, err := c.ListAppRunApplications(ctx, mine)
	require.NoError(t, err)
	var names []string
	for _, a := range apps {
		names = append(names, a.Name)
		assert.Equal(t, mine, a.ClusterID)
	}
	assert.ElementsMatch(t, []string{"web", "worker"}, names)
}

func TestAppRunASGsAndLoadBalancersAreListedAndRead(t *testing.T) {
	c, api := newAppRunMock(t)
	ctx := context.Background()
	clusterID := createAppRunCluster(t, api, "demo-cluster")
	cid := v1.ClusterID(uuid.MustParse(clusterID))

	asgResp, err := api.CreateAutoScalingGroup(ctx, &v1.CreateAutoScalingGroupRequest{
		Name:                   "demo-asg",
		Zone:                   "is1a",
		WorkerServiceClassPath: "cloud/apprun/dedicated/worker/1vcpu_2gb",
		MinNodes:               2,
		MaxNodes:               3,
		NameServers:            []v1.Ipv4{"210.188.224.10"},
		Interfaces:             []v1.AutoScalingGroupNodeInterface{{InterfaceIndex: 0, Upstream: "shared"}},
	}, v1.CreateAutoScalingGroupParams{ClusterID: cid})
	require.NoError(t, err)
	aid := asgResp.AutoScalingGroup.GetAutoScalingGroupID()
	asgID := uuid.UUID(aid).String()

	_, err = api.CreateLoadBalancer(ctx, &v1.CreateLoadBalancerRequest{
		Name:             "demo-lb",
		ServiceClassPath: "cloud/apprun/dedicated/lb/1vcpu_2gb",
		NameServers:      []v1.Ipv4{"210.188.224.10"},
		Interfaces:       []v1.LoadBalancerInterface{{InterfaceIndex: 0, Upstream: "shared"}},
	}, v1.CreateLoadBalancerParams{ClusterID: cid, AutoScalingGroupID: aid})
	require.NoError(t, err)

	asgs, err := c.ListAppRunASGs(ctx, clusterID)
	require.NoError(t, err)
	require.Len(t, asgs, 1)
	assert.Equal(t, "demo-asg", asgs[0].Name)
	assert.Equal(t, "is1a", asgs[0].Zone)

	asgDetail, err := c.GetAppRunASGDetail(ctx, clusterID, asgID)
	require.NoError(t, err)
	assert.Equal(t, []string{"210.188.224.10"}, asgDetail.NameServers)
	require.Len(t, asgDetail.Interfaces, 1)
	assert.Equal(t, "shared", asgDetail.Interfaces[0].Upstream)

	cluster, err := c.GetAppRunClusterDetail(ctx, clusterID)
	require.NoError(t, err)
	assert.Equal(t, 1, cluster.ASGCount)

	lbs, err := c.ListAppRunLBs(ctx, clusterID, asgID)
	require.NoError(t, err)
	require.Len(t, lbs, 1)
	assert.Equal(t, "demo-lb", lbs[0].Name)

	lbDetail, err := c.GetAppRunLBDetail(ctx, clusterID, asgID, lbs[0].ID)
	require.NoError(t, err)
	assert.Equal(t, "cloud/apprun/dedicated/lb/1vcpu_2gb", lbDetail.ServiceClass)

	_, err = c.ListAppRunWorkerNodes(ctx, clusterID, asgID)
	require.NoError(t, err)
}
