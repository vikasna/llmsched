package agent

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/yourusername/llmsched/pkg/pb/api/v1"
	"github.com/yourusername/llmsched/pkg/config"
)

// Agent represents a node agent
type Agent struct {
	config         *config.Config
	logger         *zap.Logger
	nodeID         string
	hostname       string
	ipAddress      string
	resourceClient pb.NodeServiceClient
	stopChan       chan struct{}
}

// NewAgent creates a new node agent
func NewAgent(cfg *config.Config, logger *zap.Logger) (*Agent, error) {
	hostname, _ := os.Hostname()

	// Connect to Resource Manager
	conn, err := grpc.Dial(cfg.GRPC.Listen,
		grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to resource manager: %w", err)
	}

	resourceClient := pb.NewNodeServiceClient(conn)

	return &Agent{
		config:         cfg,
		logger:         logger,
		hostname:       hostname,
		ipAddress:      "127.0.0.1", // Simplified
		resourceClient: resourceClient,
		stopChan:       make(chan struct{}),
	}, nil
}

// Start starts the agent
func (a *Agent) Start() error {
	// Register node
	if err := a.registerNode(); err != nil {
		return fmt.Errorf("failed to register node: %w", err)
	}

	// Start heartbeat loop
	go a.heartbeatLoop()

	a.logger.Info("Node agent started", zap.String("node_id", a.nodeID))
	return nil
}

// registerNode registers the node with the resource manager
func (a *Agent) registerNode() error {
	resources := a.collectResources()

	req := &pb.RegisterNodeRequest{
		Hostname:         a.hostname,
		IpAddress:        a.ipAddress,
		Resources:        resources,
		Pool:             "default",
		Labels:           map[string]string{"env": "development"},
		ContainerRuntime: "docker",
	}

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	resp, err := a.resourceClient.RegisterNode(ctx, req)
	if err != nil {
		return err
	}

	a.nodeID = resp.NodeId
	a.logger.Info("Node registered", zap.String("node_id", a.nodeID))
	return nil
}

// heartbeatLoop sends periodic heartbeats
func (a *Agent) heartbeatLoop() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := a.sendHeartbeat(); err != nil {
				a.logger.Error("Failed to send heartbeat", zap.Error(err))
			}
		case <-a.stopChan:
			return
		}
	}
}

// sendHeartbeat sends a heartbeat to the resource manager
func (a *Agent) sendHeartbeat() error {
	resources := a.collectResources()

	req := &pb.HeartbeatRequest{
		NodeId:      a.nodeID,
		Resources:   resources,
		RunningJobs: 0, // Simplified
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := a.resourceClient.Heartbeat(ctx, req)
	if err != nil {
		return err
	}

	a.logger.Debug("Heartbeat sent")
	return nil
}

// collectResources collects system resources
func (a *Agent) collectResources() *pb.NodeResources {
	cpuCount, _ := cpu.Counts(true)
	memInfo, _ := mem.VirtualMemory()

	totalMemGB := float64(memInfo.Total) / (1024 * 1024 * 1024)
	availMemGB := float64(memInfo.Available) / (1024 * 1024 * 1024)

	return &pb.NodeResources{
		TotalCpuCores:     int32(cpuCount),
		TotalMemoryGb:     totalMemGB,
		TotalGpuCount:     0,
		TotalGpuMemoryGb:  0,
		TotalDiskGb:       100.0, // Simplified
		AvailableCpuCores: int32(cpuCount),
		AvailableMemoryGb: availMemGB,
		AvailableGpuCount: 0,
		AvailableGpuMemoryGb: 0,
		AvailableDiskGb:   90.0, // Simplified
	}
}

// Stop stops the agent
func (a *Agent) Stop() {
	close(a.stopChan)
	a.logger.Info("Node agent stopped")
}
