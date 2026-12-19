package internal

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/google/uuid"
	apprun "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated"
	v1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
)

// appRunPageSize is the maximum page size the API accepts.
const appRunPageSize = 30

// AppRunCluster represents an AppRun Dedicated cluster resource
type AppRunCluster struct {
	ID               string
	Name             string
	ASGCount         int
	HasLetsEncrypt   bool
	ServicePrincipal string
	CreatedAt        string
}

// AppRunClusterDetail contains detailed information about an AppRun cluster
type AppRunClusterDetail struct {
	AppRunCluster
	Ports             []AppRunPort
	AutoScalingGroups []AppRunASG
}

// AppRunPort represents a load balancer port
type AppRunPort struct {
	Port     uint16
	Protocol string
}

// AppRunASG represents an auto scaling group for list display
type AppRunASG struct {
	ID              string
	Name            string
	Zone            string
	MinNodes        int32
	MaxNodes        int32
	WorkerNodeCount int32
	ServiceClass    string
	ClusterID       string // parent cluster ID for navigation
}

// AppRunASGInterface represents a network interface for ASG
type AppRunASGInterface struct {
	Index          int16
	Upstream       string
	NetmaskLen     int16
	DefaultGateway string
	PacketFilterID string
	ConnectsToLB   bool
	IPPool         []string
}

// AppRunASGDetail contains detailed information about an ASG
type AppRunASGDetail struct {
	AppRunASG
	NameServers   []string
	Interfaces    []AppRunASGInterface
	Deleting      bool
	LoadBalancers []AppRunLBDetail // LBs under this ASG
}

// AppRunWorkerNode represents a worker node
type AppRunWorkerNode struct {
	ID             string
	ResourceID     string
	Status         string
	Draining       bool
	ArchiveVersion string
	CreatedAt      string
	ErrorMessage   string
	IPAddresses    []string // flattened from network interfaces
	ClusterID      string   // parent cluster ID
	ASGID          string   // parent ASG ID
}

// Implement list.Item interface for AppRunWorkerNode
func (w AppRunWorkerNode) FilterValue() string {
	return w.ResourceID
}

func (w AppRunWorkerNode) Title() string {
	return w.ResourceID
}

func (w AppRunWorkerNode) Description() string {
	status := w.Status
	if w.Draining {
		status += " (draining)"
	}
	return fmt.Sprintf("Status: %s | IPs: %s", status, joinStrings(w.IPAddresses, ", "))
}

func joinStrings(s []string, sep string) string {
	if len(s) == 0 {
		return "-"
	}
	result := s[0]
	for i := 1; i < len(s); i++ {
		result += sep + s[i]
	}
	return result
}

// AppRunLB represents a load balancer for list display
type AppRunLB struct {
	ID           string
	Name         string
	ServiceClass string
	CreatedAt    string
	ClusterID    string // parent cluster ID
	ASGID        string // parent ASG ID
}

// AppRunLBInterface represents a load balancer network interface
type AppRunLBInterface struct {
	Index          int16
	Upstream       string
	VIP            string
	DefaultGateway string
	NetmaskLen     int16
	IPPool         []string
}

// AppRunLBDetail contains detailed information about a load balancer
type AppRunLBDetail struct {
	AppRunLB
	NameServers []string
	Interfaces  []AppRunLBInterface
	Deleting    bool
}

// AppRunApplication represents an application for list display
type AppRunApplication struct {
	ID            string
	Name          string
	ClusterID     string
	ClusterName   string
	ActiveVersion int32
	DesiredCount  int32
}

// AppRunVersion represents an application version for list display
type AppRunVersion struct {
	Version         int32
	Image           string
	ActiveNodeCount int64
	CreatedAt       string
	ApplicationID   string // parent application ID
	ClusterID       string // parent cluster ID
	IsActive        bool   // true if this is the active version
}

// Implement list.Item interface for AppRunCluster
func (c AppRunCluster) FilterValue() string {
	return c.Name
}

func (c AppRunCluster) Title() string {
	return c.Name
}

func (c AppRunCluster) Description() string {
	return fmt.Sprintf("Created: %s", c.CreatedAt)
}

// Implement list.Item interface for AppRunASG
func (a AppRunASG) FilterValue() string {
	return a.Name
}

func (a AppRunASG) Title() string {
	return a.Name
}

func (a AppRunASG) Description() string {
	return fmt.Sprintf("Zone: %s | Nodes: %d/%d-%d", a.Zone, a.WorkerNodeCount, a.MinNodes, a.MaxNodes)
}

// Implement list.Item interface for AppRunLB
func (l AppRunLB) FilterValue() string {
	return l.Name
}

func (l AppRunLB) Title() string {
	return l.Name
}

func (l AppRunLB) Description() string {
	return fmt.Sprintf("Service: %s | Created: %s", l.ServiceClass, l.CreatedAt)
}

// Implement list.Item interface for AppRunApplication
func (a AppRunApplication) FilterValue() string {
	return a.Name
}

func (a AppRunApplication) Title() string {
	return a.Name
}

func (a AppRunApplication) Description() string {
	versionStr := "-"
	if a.ActiveVersion > 0 {
		versionStr = fmt.Sprintf("v%d", a.ActiveVersion)
	}
	return fmt.Sprintf("Version: %s | DesiredCount: %d", versionStr, a.DesiredCount)
}

// Implement list.Item interface for AppRunVersion
func (v AppRunVersion) FilterValue() string {
	return fmt.Sprintf("v%d", v.Version)
}

func (v AppRunVersion) Title() string {
	return fmt.Sprintf("v%d", v.Version)
}

func (v AppRunVersion) Description() string {
	return fmt.Sprintf("Nodes: %d | %s", v.ActiveNodeCount, v.Image)
}

// formatAppRunTime formats an API timestamp (UNIX seconds) for display; zero
// (an unset field) is shown as an empty string.
func formatAppRunTime(unix int) string {
	if unix <= 0 {
		return ""
	}
	return time.Unix(int64(unix), 0).Format("2006-01-02 15:04:05")
}

func parseClusterID(s string) (v1.ClusterID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return v1.ClusterID{}, fmt.Errorf("invalid cluster ID: %w", err)
	}
	return v1.ClusterID(u), nil
}

func parseASGID(s string) (v1.AutoScalingGroupID, error) {
	u, err := uuid.Parse(s)
	if err != nil {
		return v1.AutoScalingGroupID{}, fmt.Errorf("invalid ASG ID: %w", err)
	}
	return v1.AutoScalingGroupID(u), nil
}

func ipRanges(pool []v1.IpRange) []string {
	out := make([]string, len(pool))
	for i, ip := range pool {
		out[i] = fmt.Sprintf("%s-%s", string(ip.Start), string(ip.End))
	}
	return out
}

func ipv4Strings(ns []v1.Ipv4) []string {
	out := make([]string, len(ns))
	for i, n := range ns {
		out[i] = string(n)
	}
	return out
}

func derefOr[T any](p *T, def T) T {
	if p == nil {
		return def
	}
	return *p
}

func toAppRunASG(asg v1.ReadAutoScalingGroup, clusterID string) AppRunASG {
	return AppRunASG{
		ID:              uuid.UUID(asg.AutoScalingGroupID).String(),
		Name:            asg.Name,
		Zone:            asg.Zone,
		MinNodes:        asg.MinNodes,
		MaxNodes:        asg.MaxNodes,
		WorkerNodeCount: asg.WorkerNodeCount,
		ServiceClass:    asg.WorkerServiceClassPath,
		ClusterID:       clusterID,
	}
}

// ListAppRunClusters fetches all AppRun Dedicated clusters
func (c *SakuraClient) ListAppRunClusters(ctx context.Context) ([]AppRunCluster, error) {
	slog.Info("Fetching AppRun Dedicated clusters")

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	op := apprun.NewClusterOp(client)
	var allClusters []AppRunCluster
	var cursor *v1.ClusterID
	for {
		clusters, next, err := op.List(ctx, appRunPageSize, cursor)
		if err != nil {
			slog.Error("Failed to fetch AppRun clusters", slog.Any("error", err))
			return nil, err
		}
		for _, cluster := range clusters {
			allClusters = append(allClusters, AppRunCluster{
				ID:        uuid.UUID(cluster.ClusterID).String(),
				Name:      cluster.Name,
				CreatedAt: formatAppRunTime(cluster.Created),
			})
		}
		if next == nil {
			break
		}
		cursor = next
	}

	slog.Info("Successfully fetched AppRun clusters", slog.Int("count", len(allClusters)))
	return allClusters, nil
}

// GetAppRunClusterDetail fetches detailed information about a specific cluster
func (c *SakuraClient) GetAppRunClusterDetail(ctx context.Context, clusterID string) (*AppRunClusterDetail, error) {
	slog.Info("Fetching AppRun cluster detail", slog.String("clusterID", clusterID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	id, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}

	cluster, err := apprun.NewClusterOp(client).Read(ctx, id)
	if err != nil {
		slog.Error("Failed to fetch AppRun cluster detail", slog.String("clusterID", clusterID), slog.Any("error", err))
		return nil, err
	}

	ports := make([]AppRunPort, 0, len(cluster.Ports))
	for _, p := range cluster.Ports {
		ports = append(ports, AppRunPort{
			Port:     p.Port,
			Protocol: string(p.Protocol),
		})
	}

	// The cluster itself no longer carries its ASGs; list them separately.
	asgs, err := c.ListAppRunASGs(ctx, clusterID)
	if err != nil {
		return nil, err
	}

	detail := &AppRunClusterDetail{
		AppRunCluster: AppRunCluster{
			ID:               uuid.UUID(cluster.ClusterID).String(),
			Name:             cluster.Name,
			ASGCount:         len(asgs),
			HasLetsEncrypt:   cluster.HasLetsEncryptEmail,
			ServicePrincipal: cluster.ServicePrincipalID,
			CreatedAt:        formatAppRunTime(cluster.Created),
		},
		Ports:             ports,
		AutoScalingGroups: asgs,
	}

	slog.Info("Successfully fetched AppRun cluster detail", slog.String("clusterID", clusterID))
	return detail, nil
}

// ListAppRunASGs fetches all ASGs for a specific cluster
func (c *SakuraClient) ListAppRunASGs(ctx context.Context, clusterID string) ([]AppRunASG, error) {
	slog.Info("Fetching AppRun ASGs", slog.String("clusterID", clusterID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}

	op := apprun.NewAutoScalingGroupOp(client, cid)
	var allASGs []AppRunASG
	var cursor *v1.AutoScalingGroupID
	for {
		asgs, next, err := op.List(ctx, appRunPageSize, cursor)
		if err != nil {
			slog.Error("Failed to fetch AppRun ASGs", slog.Any("error", err))
			return nil, err
		}
		for _, asg := range asgs {
			allASGs = append(allASGs, toAppRunASG(asg, clusterID))
		}
		if next == nil {
			break
		}
		cursor = next
	}

	slog.Info("Successfully fetched AppRun ASGs", slog.Int("count", len(allASGs)))
	return allASGs, nil
}

// GetAppRunASGDetail fetches detailed information about a specific ASG
func (c *SakuraClient) GetAppRunASGDetail(ctx context.Context, clusterID, asgID string) (*AppRunASGDetail, error) {
	slog.Info("Fetching AppRun ASG detail", slog.String("clusterID", clusterID), slog.String("asgID", asgID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}
	aid, err := parseASGID(asgID)
	if err != nil {
		return nil, err
	}

	asg, err := apprun.NewAutoScalingGroupOp(client, cid).Read(ctx, aid)
	if err != nil {
		slog.Error("Failed to fetch AppRun ASG detail", slog.String("asgID", asgID), slog.Any("error", err))
		return nil, err
	}

	interfaces := make([]AppRunASGInterface, len(asg.Interfaces))
	for i, iface := range asg.Interfaces {
		interfaces[i] = AppRunASGInterface{
			Index:          iface.InterfaceIndex,
			Upstream:       iface.Upstream,
			NetmaskLen:     derefOr(iface.NetmaskLen, 0),
			DefaultGateway: derefOr(iface.DefaultGateway, ""),
			PacketFilterID: derefOr(iface.PacketFilterID, ""),
			ConnectsToLB:   iface.ConnectsToLB,
			IPPool:         ipRanges(iface.IpPool),
		}
	}

	detail := &AppRunASGDetail{
		AppRunASG: AppRunASG{
			ID:              uuid.UUID(asg.AutoScalingGroupID).String(),
			Name:            asg.Name,
			Zone:            asg.Zone,
			MinNodes:        asg.MinNodes,
			MaxNodes:        asg.MaxNodes,
			WorkerNodeCount: asg.CurrentNodes,
			ServiceClass:    asg.WorkerServiceClassPath,
			ClusterID:       clusterID,
		},
		NameServers: ipv4Strings(asg.NameServers),
		Interfaces:  interfaces,
		Deleting:    asg.Deleting,
	}

	slog.Info("Successfully fetched AppRun ASG detail", slog.String("asgID", asgID))
	return detail, nil
}

// ListAppRunWorkerNodes fetches all worker nodes for a specific ASG
func (c *SakuraClient) ListAppRunWorkerNodes(ctx context.Context, clusterID, asgID string) ([]AppRunWorkerNode, error) {
	slog.Info("Fetching AppRun Worker Nodes", slog.String("clusterID", clusterID), slog.String("asgID", asgID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}
	aid, err := parseASGID(asgID)
	if err != nil {
		return nil, err
	}

	op := apprun.NewWorkerNodeOp(client, cid, aid)
	var allNodes []AppRunWorkerNode
	var cursor *v1.WorkerNodeID
	for {
		nodes, next, err := op.List(ctx, appRunPageSize, cursor)
		if err != nil {
			slog.Error("Failed to fetch AppRun Worker Nodes", slog.Any("error", err))
			return nil, err
		}
		for _, node := range nodes {
			var ipAddresses []string
			for _, iface := range node.NetworkInterfaces {
				for _, addr := range iface.Addresses {
					ipAddresses = append(ipAddresses, addr.Address)
				}
			}

			resourceID := ""
			if !node.ResourceID.Null {
				resourceID = node.ResourceID.Value
			}

			allNodes = append(allNodes, AppRunWorkerNode{
				ID:             uuid.UUID(node.WorkerNodeID).String(),
				ResourceID:     resourceID,
				Status:         string(node.Status),
				Draining:       node.Draining,
				ArchiveVersion: node.ArchiveVersion.Or(""),
				CreatedAt:      formatAppRunTime(node.Created),
				ErrorMessage:   node.CreateErrorMessage.Or(""),
				IPAddresses:    ipAddresses,
				ClusterID:      clusterID,
				ASGID:          asgID,
			})
		}
		if next == nil {
			break
		}
		cursor = next
	}

	slog.Info("Successfully fetched AppRun Worker Nodes", slog.Int("count", len(allNodes)))
	return allNodes, nil
}

// ListAppRunLBs fetches all load balancers for a specific ASG
func (c *SakuraClient) ListAppRunLBs(ctx context.Context, clusterID, asgID string) ([]AppRunLB, error) {
	slog.Info("Fetching AppRun LBs", slog.String("clusterID", clusterID), slog.String("asgID", asgID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}
	aid, err := parseASGID(asgID)
	if err != nil {
		return nil, err
	}

	op := apprun.NewLoadBalancerOp(client, cid, aid)
	var allLBs []AppRunLB
	var cursor *v1.LoadBalancerID
	for {
		lbs, next, err := op.List(ctx, appRunPageSize, cursor)
		if err != nil {
			slog.Error("Failed to fetch AppRun LBs", slog.Any("error", err))
			return nil, err
		}
		for _, lb := range lbs {
			allLBs = append(allLBs, AppRunLB{
				ID:           uuid.UUID(lb.LoadBalancerID).String(),
				Name:         lb.Name,
				ServiceClass: lb.ServiceClassPath,
				CreatedAt:    formatAppRunTime(lb.Created),
				ClusterID:    clusterID,
				ASGID:        asgID,
			})
		}
		if next == nil {
			break
		}
		cursor = next
	}

	slog.Info("Successfully fetched AppRun LBs", slog.Int("count", len(allLBs)))
	return allLBs, nil
}

// ListAppRunApplications fetches all applications for a specific cluster
func (c *SakuraClient) ListAppRunApplications(ctx context.Context, clusterID string) ([]AppRunApplication, error) {
	slog.Info("Fetching AppRun Applications", slog.String("clusterID", clusterID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}

	// The SDK's ApplicationOp.List has no cluster filter, so use the
	// generated client directly to keep filtering on the server side.
	var allApps []AppRunApplication
	var cursor v1.OptApplicationID
	for {
		resp, err := client.ListApplications(ctx, v1.ListApplicationsParams{
			ClusterID: v1.NewOptClusterID(cid),
			MaxItems:  appRunPageSize,
			Cursor:    cursor,
		})
		if err != nil {
			slog.Error("Failed to fetch AppRun Applications", slog.Any("error", err))
			return nil, err
		}
		for _, app := range resp.Applications {
			activeVersion := int32(0)
			if !app.ActiveVersion.Null {
				activeVersion = int32(app.ActiveVersion.Value)
			}
			desiredCount := int32(0)
			if !app.DesiredCount.Null {
				desiredCount = app.DesiredCount.Value
			}
			allApps = append(allApps, AppRunApplication{
				ID:            uuid.UUID(app.ApplicationID).String(),
				Name:          app.Name,
				ClusterID:     clusterID,
				ClusterName:   app.ClusterName,
				ActiveVersion: activeVersion,
				DesiredCount:  desiredCount,
			})
		}
		if !resp.NextCursor.Set {
			break
		}
		cursor = resp.NextCursor
	}

	slog.Info("Successfully fetched AppRun Applications", slog.Int("count", len(allApps)))
	return allApps, nil
}

// ListAppRunVersions fetches all versions for a specific application
func (c *SakuraClient) ListAppRunVersions(ctx context.Context, applicationID, clusterID string, activeVersion int32) ([]AppRunVersion, error) {
	slog.Info("Fetching AppRun Versions", slog.String("applicationID", applicationID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	parsed, err := uuid.Parse(applicationID)
	if err != nil {
		return nil, fmt.Errorf("invalid application ID: %w", err)
	}

	op := apprun.NewVersionOp(client, v1.ApplicationID(parsed))
	var allVersions []AppRunVersion
	var cursor *v1.ApplicationVersionNumber
	for {
		versions, next, err := op.List(ctx, appRunPageSize, cursor)
		if err != nil {
			slog.Error("Failed to fetch AppRun Versions", slog.Any("error", err))
			return nil, err
		}
		for _, ver := range versions {
			allVersions = append(allVersions, AppRunVersion{
				Version:         int32(ver.Version),
				Image:           ver.Image,
				ActiveNodeCount: ver.ActiveNodeCount,
				CreatedAt:       formatAppRunTime(ver.Created),
				ApplicationID:   applicationID,
				ClusterID:       clusterID,
				IsActive:        int32(ver.Version) == activeVersion,
			})
		}
		if next == nil {
			break
		}
		cursor = next
	}

	slog.Info("Successfully fetched AppRun Versions", slog.Int("count", len(allVersions)))
	return allVersions, nil
}

// GetAppRunLBDetail fetches detailed information about a specific load balancer
func (c *SakuraClient) GetAppRunLBDetail(ctx context.Context, clusterID, asgID, lbID string) (*AppRunLBDetail, error) {
	slog.Info("Fetching AppRun LB detail", slog.String("lbID", lbID))

	client, err := c.GetAppRunClient()
	if err != nil {
		slog.Error("Failed to get AppRun client", slog.Any("error", err))
		return nil, err
	}

	cid, err := parseClusterID(clusterID)
	if err != nil {
		return nil, err
	}
	aid, err := parseASGID(asgID)
	if err != nil {
		return nil, err
	}
	parsedLB, err := uuid.Parse(lbID)
	if err != nil {
		return nil, fmt.Errorf("invalid LB ID: %w", err)
	}

	lb, err := apprun.NewLoadBalancerOp(client, cid, aid).Read(ctx, v1.LoadBalancerID(parsedLB))
	if err != nil {
		slog.Error("Failed to fetch AppRun LB detail", slog.String("lbID", lbID), slog.Any("error", err))
		return nil, err
	}

	interfaces := make([]AppRunLBInterface, len(lb.Interfaces))
	for i, iface := range lb.Interfaces {
		interfaces[i] = AppRunLBInterface{
			Index:          iface.InterfaceIndex,
			Upstream:       iface.Upstream,
			VIP:            derefOr(iface.Vip, ""),
			DefaultGateway: derefOr(iface.DefaultGateway, ""),
			NetmaskLen:     derefOr(iface.NetmaskLen, 0),
			IPPool:         ipRanges(iface.IpPool),
		}
	}

	detail := &AppRunLBDetail{
		AppRunLB: AppRunLB{
			ID:           uuid.UUID(lb.LoadBalancerID).String(),
			Name:         lb.Name,
			ServiceClass: lb.ServiceClassPath,
			CreatedAt:    formatAppRunTime(lb.Created),
			ClusterID:    clusterID,
			ASGID:        asgID,
		},
		NameServers: ipv4Strings(lb.NameServers),
		Interfaces:  interfaces,
		Deleting:    lb.Deleting,
	}

	slog.Info("Successfully fetched AppRun LB detail", slog.String("lbID", lbID))
	return detail, nil
}
