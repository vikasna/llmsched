package resourcemgr

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/yourusername/llmsched/pkg/pb/api/v1"
	"github.com/yourusername/llmsched/pkg/config"
	"github.com/yourusername/llmsched/pkg/msgbus"
	"github.com/yourusername/llmsched/pkg/models"
)

// Server implements the NodeService gRPC server
type Server struct {
	pb.UnimplementedNodeServiceServer
	db     *sqlx.DB
	msgbus *msgbus.Client
	logger *zap.Logger
}

// NewServer creates a new resource manager server
func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	db, err := sqlx.Connect("postgres", cfg.Database.GetDatabaseDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	mb, err := msgbus.NewClient(cfg.MessageBus.URLs, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to message bus: %w", err)
	}

	server := &Server{
		db:     db,
		msgbus: mb,
		logger: logger,
	}

	// Start heartbeat monitor
	go server.monitorHeartbeats()

	return server, nil
}

// RegisterNode registers a new node
func (s *Server) RegisterNode(ctx context.Context, req *pb.RegisterNodeRequest) (*pb.RegisterNodeResponse, error) {
	nodeID := uuid.New().String()
	now := time.Now()

	resources := map[string]interface{}{
		"total_cpu_cores":        req.Resources.TotalCpuCores,
		"total_memory_gb":        req.Resources.TotalMemoryGb,
		"total_gpu_count":        req.Resources.TotalGpuCount,
		"total_gpu_memory_gb":    req.Resources.TotalGpuMemoryGb,
		"total_disk_gb":          req.Resources.TotalDiskGb,
		"available_cpu_cores":    req.Resources.AvailableCpuCores,
		"available_memory_gb":    req.Resources.AvailableMemoryGb,
		"available_gpu_count":    req.Resources.AvailableGpuCount,
		"available_gpu_memory_gb": req.Resources.AvailableGpuMemoryGb,
		"available_disk_gb":      req.Resources.AvailableDiskGb,
	}
	resourcesJSON, _ := json.Marshal(resources)
	labelsJSON, _ := json.Marshal(req.Labels)
	capabilitiesJSON, _ := json.Marshal(req.Capabilities)

	query := `
		INSERT INTO nodes (id, hostname, ip_address, status, registered_at, last_heartbeat,
		                   resources, pool, labels, capabilities, container_runtime)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		ON CONFLICT (hostname) DO UPDATE
		SET status = $4, last_heartbeat = $6, resources = $7, updated_at = $5
		RETURNING id
	`

	var returnedID string
	err := s.db.QueryRowContext(ctx, query, nodeID, req.Hostname, req.IpAddress,
		models.NodeStatusOnline, now, now, resourcesJSON, req.Pool,
		labelsJSON, capabilitiesJSON, req.ContainerRuntime).Scan(&returnedID)
	if err != nil {
		s.logger.Error("Failed to register node", zap.Error(err))
		return nil, fmt.Errorf("failed to register node: %w", err)
	}

	s.logger.Info("Node registered",
		zap.String("node_id", returnedID),
		zap.String("hostname", req.Hostname))

	return &pb.RegisterNodeResponse{
		NodeId:  returnedID,
		Success: true,
	}, nil
}

// Heartbeat processes node heartbeat
func (s *Server) Heartbeat(ctx context.Context, req *pb.HeartbeatRequest) (*pb.HeartbeatResponse, error) {
	now := time.Now()

	resources := map[string]interface{}{
		"total_cpu_cores":         req.Resources.TotalCpuCores,
		"total_memory_gb":         req.Resources.TotalMemoryGb,
		"total_gpu_count":         req.Resources.TotalGpuCount,
		"total_gpu_memory_gb":     req.Resources.TotalGpuMemoryGb,
		"total_disk_gb":           req.Resources.TotalDiskGb,
		"available_cpu_cores":     req.Resources.AvailableCpuCores,
		"available_memory_gb":     req.Resources.AvailableMemoryGb,
		"available_gpu_count":     req.Resources.AvailableGpuCount,
		"available_gpu_memory_gb": req.Resources.AvailableGpuMemoryGb,
		"available_disk_gb":       req.Resources.AvailableDiskGb,
	}
	resourcesJSON, _ := json.Marshal(resources)

	query := `
		UPDATE nodes
		SET last_heartbeat = $1, resources = $2, running_jobs = $3,
		    status = $4, updated_at = $1
		WHERE id = $5
	`

	_, err := s.db.ExecContext(ctx, query, now, resourcesJSON, req.RunningJobs,
		models.NodeStatusOnline, req.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to process heartbeat: %w", err)
	}

	return &pb.HeartbeatResponse{
		Success:   true,
		Timestamp: timestamppb.New(now),
	}, nil
}

// GetNode retrieves node information
func (s *Server) GetNode(ctx context.Context, req *pb.GetNodeRequest) (*pb.GetNodeResponse, error) {
	var node struct {
		ID               string         `db:"id"`
		Hostname         string         `db:"hostname"`
		IPAddress        string         `db:"ip_address"`
		Status           string         `db:"status"`
		RegisteredAt     time.Time      `db:"registered_at"`
		LastHeartbeat    time.Time      `db:"last_heartbeat"`
		Resources        []byte         `db:"resources"`
		Pool             string         `db:"pool"`
		Labels           []byte         `db:"labels"`
		RunningJobs      int            `db:"running_jobs"`
		TotalJobsRun     int            `db:"total_jobs_run"`
	}

	query := `SELECT id, hostname, ip_address, status, registered_at, last_heartbeat,
	                 resources, pool, labels, running_jobs, total_jobs_run
	          FROM nodes WHERE id = $1`

	err := s.db.GetContext(ctx, &node, query, req.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to get node: %w", err)
	}

	var resources map[string]interface{}
	json.Unmarshal(node.Resources, &resources)

	var labels map[string]string
	json.Unmarshal(node.Labels, &labels)

	nodeInfo := &pb.NodeInfo{
		NodeId:        node.ID,
		Hostname:      node.Hostname,
		IpAddress:     node.IPAddress,
		Status:        node.Status,
		RegisteredAt:  timestamppb.New(node.RegisteredAt),
		LastHeartbeat: timestamppb.New(node.LastHeartbeat),
		Pool:          node.Pool,
		Labels:        labels,
		RunningJobs:   int32(node.RunningJobs),
		TotalJobsRun:  int32(node.TotalJobsRun),
		Resources: &pb.NodeResources{
			TotalCpuCores:         int32(resources["total_cpu_cores"].(float64)),
			TotalMemoryGb:         resources["total_memory_gb"].(float64),
			TotalGpuCount:         int32(resources["total_gpu_count"].(float64)),
			TotalGpuMemoryGb:      resources["total_gpu_memory_gb"].(float64),
			TotalDiskGb:           resources["total_disk_gb"].(float64),
			AvailableCpuCores:     int32(resources["available_cpu_cores"].(float64)),
			AvailableMemoryGb:     resources["available_memory_gb"].(float64),
			AvailableGpuCount:     int32(resources["available_gpu_count"].(float64)),
			AvailableGpuMemoryGb:  resources["available_gpu_memory_gb"].(float64),
			AvailableDiskGb:       resources["available_disk_gb"].(float64),
		},
	}

	return &pb.GetNodeResponse{Node: nodeInfo}, nil
}

// ListNodes lists nodes with optional filters
func (s *Server) ListNodes(ctx context.Context, req *pb.ListNodesRequest) (*pb.ListNodesResponse, error) {
	query := `SELECT id, hostname, ip_address, status, registered_at, last_heartbeat,
	                 resources, pool, running_jobs, total_jobs_run
	          FROM nodes WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if req.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.Pool != "" {
		query += fmt.Sprintf(" AND pool = $%d", argIdx)
		args = append(args, req.Pool)
		argIdx++
	}

	query += " ORDER BY hostname"

	if req.Limit > 0 {
		query += fmt.Sprintf(" LIMIT $%d", argIdx)
		args = append(args, req.Limit)
		argIdx++
	}
	if req.Offset > 0 {
		query += fmt.Sprintf(" OFFSET $%d", argIdx)
		args = append(args, req.Offset)
	}

	rows, err := s.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list nodes: %w", err)
	}
	defer rows.Close()

	var nodes []*pb.NodeInfo
	for rows.Next() {
		var node struct {
			ID            string    `db:"id"`
			Hostname      string    `db:"hostname"`
			IPAddress     string    `db:"ip_address"`
			Status        string    `db:"status"`
			RegisteredAt  time.Time `db:"registered_at"`
			LastHeartbeat time.Time `db:"last_heartbeat"`
			Resources     []byte    `db:"resources"`
			Pool          string    `db:"pool"`
			RunningJobs   int       `db:"running_jobs"`
			TotalJobsRun  int       `db:"total_jobs_run"`
		}

		if err := rows.Scan(&node.ID, &node.Hostname, &node.IPAddress,
			&node.Status, &node.RegisteredAt, &node.LastHeartbeat,
			&node.Resources, &node.Pool, &node.RunningJobs, &node.TotalJobsRun); err != nil {
			continue
		}

		var resources map[string]interface{}
		json.Unmarshal(node.Resources, &resources)

		nodes = append(nodes, &pb.NodeInfo{
			NodeId:        node.ID,
			Hostname:      node.Hostname,
			IpAddress:     node.IPAddress,
			Status:        node.Status,
			RegisteredAt:  timestamppb.New(node.RegisteredAt),
			LastHeartbeat: timestamppb.New(node.LastHeartbeat),
			Pool:          node.Pool,
			RunningJobs:   int32(node.RunningJobs),
			TotalJobsRun:  int32(node.TotalJobsRun),
		})
	}

	return &pb.ListNodesResponse{
		Nodes: nodes,
		Total: int32(len(nodes)),
	}, nil
}

// UpdateNodeResources updates node resources
func (s *Server) UpdateNodeResources(ctx context.Context, req *pb.UpdateNodeResourcesRequest) (*pb.UpdateNodeResourcesResponse, error) {
	resources := map[string]interface{}{
		"total_cpu_cores":         req.Resources.TotalCpuCores,
		"total_memory_gb":         req.Resources.TotalMemoryGb,
		"total_gpu_count":         req.Resources.TotalGpuCount,
		"total_gpu_memory_gb":     req.Resources.TotalGpuMemoryGb,
		"total_disk_gb":           req.Resources.TotalDiskGb,
		"available_cpu_cores":     req.Resources.AvailableCpuCores,
		"available_memory_gb":     req.Resources.AvailableMemoryGb,
		"available_gpu_count":     req.Resources.AvailableGpuCount,
		"available_gpu_memory_gb": req.Resources.AvailableGpuMemoryGb,
		"available_disk_gb":       req.Resources.AvailableDiskGb,
	}
	resourcesJSON, _ := json.Marshal(resources)

	query := `UPDATE nodes SET resources = $1, updated_at = $2 WHERE id = $3`
	_, err := s.db.ExecContext(ctx, query, resourcesJSON, time.Now(), req.NodeId)
	if err != nil {
		return nil, fmt.Errorf("failed to update node resources: %w", err)
	}

	return &pb.UpdateNodeResourcesResponse{Success: true}, nil
}

// monitorHeartbeats monitors node heartbeats and marks offline nodes
func (s *Server) monitorHeartbeats() {
	ticker := time.NewTicker(30 * time.Second)
	defer ticker.Stop()

	for range ticker.C {
		query := `
			UPDATE nodes
			SET status = $1, updated_at = $2
			WHERE last_heartbeat < $3 AND status = $4
		`
		threshold := time.Now().Add(-2 * time.Minute)
		_, err := s.db.Exec(query, models.NodeStatusOffline, time.Now(), threshold, models.NodeStatusOnline)
		if err != nil {
			s.logger.Error("Failed to update offline nodes", zap.Error(err))
		}
	}
}

// Close closes database and message bus connections
func (s *Server) Close() error {
	s.msgbus.Close()
	return s.db.Close()
}
