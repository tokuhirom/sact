package internal

import (
	"context"
	"fmt"
	"log/slog"
	"os"

	"github.com/sacloud/iaas-api-go"
	"github.com/sacloud/iaas-api-go/helper/api"

	apprun "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated"
	apprunv1 "github.com/sacloud/sacloud-sdk-go/api/apprun-dedicated/apis/v1"
	"github.com/sacloud/sacloud-sdk-go/common/saclient"
)

// ResourceType represents different cloud resource types
type ResourceType int

const (
	ResourceTypeServer ResourceType = iota
	ResourceTypeSwitch
	ResourceTypeDNS
	ResourceTypeELB
	ResourceTypeGSLB
	ResourceTypeDB
	ResourceTypeDisk
	ResourceTypeArchive
	ResourceTypeInternet
	ResourceTypeVPCRouter
	ResourceTypePacketFilter
	ResourceTypeLoadBalancer
	ResourceTypeNFS
	ResourceTypeSSHKey
	ResourceTypeAutoBackup
	ResourceTypeSimpleMonitor
	ResourceTypeBridge
	ResourceTypeContainerRegistry
	ResourceTypeAppRunDedicated
	ResourceTypeMonitoringLogStorage
	ResourceTypeMonitoringMetricsStorage
	ResourceTypeMonitoringTraceStorage
)

// AllResourceTypes returns all available resource types
var AllResourceTypes = []ResourceType{
	ResourceTypeServer,
	ResourceTypeSwitch,
	ResourceTypeDNS,
	ResourceTypeELB,
	ResourceTypeGSLB,
	ResourceTypeDB,
	ResourceTypeDisk,
	ResourceTypeArchive,
	ResourceTypeInternet,
	ResourceTypeVPCRouter,
	ResourceTypePacketFilter,
	ResourceTypeLoadBalancer,
	ResourceTypeNFS,
	ResourceTypeSSHKey,
	ResourceTypeAutoBackup,
	ResourceTypeSimpleMonitor,
	ResourceTypeBridge,
	ResourceTypeContainerRegistry,
	ResourceTypeAppRunDedicated,
	ResourceTypeMonitoringLogStorage,
	ResourceTypeMonitoringMetricsStorage,
	ResourceTypeMonitoringTraceStorage,
}

func (r ResourceType) String() string {
	switch r {
	case ResourceTypeServer:
		return "Server"
	case ResourceTypeSwitch:
		return "Switch"
	case ResourceTypeDNS:
		return "DNS"
	case ResourceTypeELB:
		return "ELB"
	case ResourceTypeGSLB:
		return "GSLB"
	case ResourceTypeDB:
		return "DB"
	case ResourceTypeDisk:
		return "Disk"
	case ResourceTypeArchive:
		return "Archive"
	case ResourceTypeInternet:
		return "Internet"
	case ResourceTypeVPCRouter:
		return "VPCRouter"
	case ResourceTypePacketFilter:
		return "PacketFilter"
	case ResourceTypeLoadBalancer:
		return "LoadBalancer"
	case ResourceTypeNFS:
		return "NFS"
	case ResourceTypeSSHKey:
		return "SSHKey"
	case ResourceTypeAutoBackup:
		return "AutoBackup"
	case ResourceTypeSimpleMonitor:
		return "SimpleMonitor"
	case ResourceTypeBridge:
		return "Bridge"
	case ResourceTypeContainerRegistry:
		return "ContainerRegistry"
	case ResourceTypeAppRunDedicated:
		return "AppRun Dedicated"
	case ResourceTypeMonitoringLogStorage:
		return "Monitoring Suite - Log Storage"
	case ResourceTypeMonitoringMetricsStorage:
		return "Monitoring Suite - Metrics Storage"
	case ResourceTypeMonitoringTraceStorage:
		return "Monitoring Suite - Trace Storage"
	default:
		return "Unknown"
	}
}

type SakuraClient struct {
	caller       iaas.APICaller
	zone         string
	apprunClient *apprunv1.Client
}

func NewSakuraClient(opts *api.CallerOptions, zone string) (*SakuraClient, error) {
	if zone == "" {
		slog.Error("Zone is empty")
		return nil, fmt.Errorf("zone must be specified")
	}

	slog.Info("Creating Sakura Cloud API caller", slog.String("zone", zone))

	caller := api.NewCallerWithOptions(opts)

	slog.Info("Sakura Cloud API caller created successfully!", slog.String("zone", zone))

	return &SakuraClient{
		caller: caller,
		zone:   zone,
	}, nil
}

func (c *SakuraClient) SetZone(zone string) {
	slog.Info("Switching zone",
		slog.String("from", c.zone),
		slog.String("to", zone))
	c.zone = zone
}

func (c *SakuraClient) GetZone() string {
	return c.zone
}

func (c *SakuraClient) GetAuthStatus(ctx context.Context) (*iaas.AuthStatus, error) {
	op := iaas.NewAuthStatusOp(c.caller)
	return op.Read(ctx)
}

// GetAppRunClient returns the AppRun Dedicated API client (lazy initialization).
// Credentials and the endpoint come from the usacloud profile or the
// environment, including the SAKURA_ENDPOINTS_APPRUN_DEDICATED override.
func (c *SakuraClient) GetAppRunClient() (*apprunv1.Client, error) {
	if c.apprunClient != nil {
		return c.apprunClient, nil
	}

	var sa saclient.Client
	if err := sa.SetEnviron(os.Environ()); err != nil {
		return nil, fmt.Errorf("failed to load credentials for AppRun Dedicated: %w", err)
	}

	apprunClient, err := apprun.NewClient(&sa)
	if err != nil {
		return nil, fmt.Errorf("failed to create AppRun client: %w", err)
	}

	c.apprunClient = apprunClient
	return c.apprunClient, nil
}
