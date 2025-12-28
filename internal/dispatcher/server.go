package dispatcher

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jmoiron/sqlx"
	_ "github.com/lib/pq"
	"go.uber.org/zap"
	"google.golang.org/protobuf/types/known/timestamppb"

	pb "github.com/yourusername/llmsched/pkg/pb/api/v1"
	"github.com/yourusername/llmsched/pkg/config"
	"github.com/yourusername/llmsched/pkg/msgbus"
)

// Server implements the DispatcherService gRPC server
type Server struct {
	pb.UnimplementedDispatcherServiceServer
	db     *sqlx.DB
	msgbus *msgbus.Client
	logger *zap.Logger
}

// NewServer creates a new dispatcher server
func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Connect to database
	dsn := fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Database.Host, cfg.Database.Port, cfg.Database.User,
		cfg.Database.Password, cfg.Database.Database, cfg.Database.SSLMode)

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Connect to message bus
	mb, err := msgbus.NewClient(cfg.MessageBus.URLs, logger)
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("failed to connect to message bus: %w", err)
	}

	server := &Server{
		db:     db,
		msgbus: mb,
		logger: logger,
	}

	// Subscribe to job scheduling events
	if err := server.subscribeToEvents(); err != nil {
		db.Close()
		mb.Close()
		return nil, fmt.Errorf("failed to subscribe to events: %w", err)
	}

	return server, nil
}

// Close closes the server connections
func (s *Server) Close() error {
	if s.msgbus != nil {
		s.msgbus.Close()
	}
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// subscribeToEvents subscribes to job scheduling events
func (s *Server) subscribeToEvents() error {
	// Subscribe to job.scheduled events
	_, err := s.msgbus.Subscribe("job.scheduled", func(data []byte) error {
		var event struct {
			JobID  string `json:"job_id"`
			NodeID string `json:"node_id"`
		}
		if err := json.Unmarshal(data, &event); err != nil {
			s.logger.Error("Failed to unmarshal job.scheduled event", zap.Error(err))
			return err
		}

		s.logger.Info("Received job.scheduled event", zap.String("job_id", event.JobID), zap.String("node_id", event.NodeID))

		// Dispatch the job
		ctx := context.Background()
		if err := s.dispatchJob(ctx, event.JobID, event.NodeID); err != nil {
			s.logger.Error("Failed to dispatch job", zap.String("job_id", event.JobID), zap.Error(err))
			return err
		}
		return nil
	})
	return err
}

// dispatchJob dispatches a job to a node
func (s *Server) dispatchJob(ctx context.Context, jobID, nodeID string) error {
	// Update job status to running and assign to node
	query := `UPDATE jobs SET status = 'running', node_id = $1, started_at = $2 WHERE id = $3 AND status = 'scheduled'`
	result, err := s.db.ExecContext(ctx, query, nodeID, time.Now(), jobID)
	if err != nil {
		return fmt.Errorf("failed to update job: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("job not found or not in scheduled state")
	}

	// Publish job.dispatched event
	event := map[string]interface{}{
		"job_id":  jobID,
		"node_id": nodeID,
	}
	eventData, _ := json.Marshal(event)
	if err := s.msgbus.Publish("job.dispatched", eventData); err != nil {
		s.logger.Error("Failed to publish job.dispatched event", zap.Error(err))
	}

	s.logger.Info("Job dispatched", zap.String("job_id", jobID), zap.String("node_id", nodeID))
	return nil
}

// AssignJob implements the AssignJob RPC
func (s *Server) AssignJob(ctx context.Context, req *pb.AssignJobRequest) (*pb.AssignJobResponse, error) {
	s.logger.Info("AssignJob called", zap.String("job_id", req.JobId), zap.String("node_id", req.NodeId))

	if err := s.dispatchJob(ctx, req.JobId, req.NodeId); err != nil {
		return &pb.AssignJobResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &pb.AssignJobResponse{
		Success: true,
		Message: "Job assigned successfully",
	}, nil
}

// ReportJobStatus implements the ReportJobStatus RPC
func (s *Server) ReportJobStatus(ctx context.Context, req *pb.ReportJobStatusRequest) (*pb.ReportJobStatusResponse, error) {
	s.logger.Info("ReportJobStatus called",
		zap.String("job_id", req.JobId),
		zap.String("node_id", req.NodeId),
		zap.String("status", req.Status))

	// Update job status in database
	var query string
	var args []interface{}

	if req.Status == "completed" || req.Status == "failed" {
		query = `UPDATE jobs SET status = $1, completed_at = $2, exit_code = $3 WHERE id = $4`
		exitCode := sql.NullInt32{Int32: req.ExitCode, Valid: req.ExitCode != 0}
		args = []interface{}{req.Status, time.Now(), exitCode, req.JobId}
	} else {
		query = `UPDATE jobs SET status = $1 WHERE id = $2`
		args = []interface{}{req.Status, req.JobId}
	}

	if _, err := s.db.ExecContext(ctx, query, args...); err != nil {
		return nil, fmt.Errorf("failed to update job status: %w", err)
	}

	// Log error message if present
	if req.ErrorMessage != "" {
		logQuery := `INSERT INTO job_logs (job_id, timestamp, level, message)
		             VALUES ($1, $2, 'error', $3)`
		s.db.ExecContext(ctx, logQuery, req.JobId, time.Now(), req.ErrorMessage)
	}

	// Publish job status event
	event := map[string]interface{}{
		"job_id":  req.JobId,
		"node_id": req.NodeId,
		"status":  req.Status,
	}
	eventData, _ := json.Marshal(event)
	eventType := fmt.Sprintf("job.%s", req.Status)
	if err := s.msgbus.Publish(eventType, eventData); err != nil {
		s.logger.Error("Failed to publish job status event", zap.Error(err))
	}

	return &pb.ReportJobStatusResponse{Success: true}, nil
}

// StreamJobLogs implements the StreamJobLogs RPC (server streaming)
func (s *Server) StreamJobLogs(req *pb.StreamJobLogsRequest, stream pb.DispatcherService_StreamJobLogsServer) error {
	s.logger.Info("StreamJobLogs called", zap.String("job_id", req.JobId))

	// Query job logs from database
	query := `SELECT timestamp, level, message FROM job_logs
	          WHERE job_id = $1 ORDER BY timestamp ASC`

	rows, err := s.db.Queryx(query, req.JobId)
	if err != nil {
		return fmt.Errorf("failed to query job logs: %w", err)
	}
	defer rows.Close()

	for rows.Next() {
		var timestamp time.Time
		var level, message string
		if err := rows.Scan(&timestamp, &level, &message); err != nil {
			return fmt.Errorf("failed to scan log row: %w", err)
		}

		logEntry := &pb.LogEntry{
			JobId:     req.JobId,
			Message:   message,
			Timestamp: timestamppb.New(timestamp),
			Level:     level,
		}

		if err := stream.Send(logEntry); err != nil {
			return fmt.Errorf("failed to send log entry: %w", err)
		}
	}

	return nil
}
