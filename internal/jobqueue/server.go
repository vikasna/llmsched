package jobqueue

import (
	"context"
	"database/sql"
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

// Server implements the JobService gRPC server
type Server struct {
	pb.UnimplementedJobServiceServer
	db     *sqlx.DB
	msgbus *msgbus.Client
	logger *zap.Logger
}

// NewServer creates a new job queue server
func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Connect to database
	db, err := sqlx.Connect("postgres", cfg.Database.GetDatabaseDSN())
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// Connect to message bus
	mb, err := msgbus.NewClient(cfg.MessageBus.URLs, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to message bus: %w", err)
	}

	return &Server{
		db:     db,
		msgbus: mb,
		logger: logger,
	}, nil
}

// SubmitJob submits a new job
func (s *Server) SubmitJob(ctx context.Context, req *pb.SubmitJobRequest) (*pb.SubmitJobResponse, error) {
	jobID := uuid.New().String()
	now := time.Now()

	// Convert resources to JSON
	resources := map[string]interface{}{
		"cpu_cores":      req.Resources.CpuCores,
		"memory_gb":      req.Resources.MemoryGb,
		"gpu_count":      req.Resources.GpuCount,
		"gpu_memory_gb":  req.Resources.GpuMemoryGb,
		"disk_gb":        req.Resources.DiskGb,
	}
	resourcesJSON, _ := json.Marshal(resources)

	var containerJSON []byte
	if req.Container != nil {
		container := map[string]interface{}{
			"image":       req.Container.Image,
			"pull_policy": req.Container.PullPolicy,
			"entrypoint":  req.Container.Entrypoint,
			"working_dir": req.Container.WorkingDir,
			"user":        req.Container.User,
			"environment": req.Container.Environment,
		}
		containerJSON, _ = json.Marshal(container)
	} else {
		containerJSON = []byte("null")
	}

	var environmentJSON []byte
	if req.Environment != nil && len(req.Environment) > 0 {
		environmentJSON, _ = json.Marshal(req.Environment)
	} else {
		environmentJSON = []byte("null")
	}

	var tagsJSON []byte
	if req.Tags != nil && len(req.Tags) > 0 {
		tagsJSON, _ = json.Marshal(req.Tags)
	} else {
		tagsJSON = []byte("null")
	}

	// Insert job into database
	query := `
		INSERT INTO jobs (id, name, user_id, status, priority, queue, submitted_at,
		                  script, resources, container, environment, tags)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
	`
	_, err := s.db.ExecContext(ctx, query, jobID, req.Name, req.UserId,
		models.JobStatusPending, req.Priority, req.Queue, now,
		req.Script, resourcesJSON, containerJSON, environmentJSON, tagsJSON)
	if err != nil {
		s.logger.Error("Failed to insert job", zap.Error(err))
		return nil, fmt.Errorf("failed to insert job: %w", err)
	}

	// Publish job submitted event
	event := models.JobEvent{
		EventID:   uuid.New().String(),
		EventType: "job.submitted",
		JobID:     jobID,
		Timestamp: now,
		UserID:    req.UserId,
	}
	s.msgbus.Publish("job.submitted", event)

	s.logger.Info("Job submitted", zap.String("job_id", jobID), zap.String("name", req.Name))

	return &pb.SubmitJobResponse{
		JobId:       jobID,
		Status:      string(models.JobStatusPending),
		SubmittedAt: timestamppb.New(now),
	}, nil
}

// GetJob retrieves a job by ID
func (s *Server) GetJob(ctx context.Context, req *pb.GetJobRequest) (*pb.GetJobResponse, error) {
	var job struct {
		ID           string         `db:"id"`
		Name         string         `db:"name"`
		UserID       string         `db:"user_id"`
		Status       string         `db:"status"`
		Priority     string         `db:"priority"`
		Queue        string         `db:"queue"`
		SubmittedAt  time.Time      `db:"submitted_at"`
		ScheduledAt  sql.NullTime   `db:"scheduled_at"`
		StartedAt    sql.NullTime   `db:"started_at"`
		CompletedAt  sql.NullTime   `db:"completed_at"`
		Script       string         `db:"script"`
		ExitCode     sql.NullInt32  `db:"exit_code"`
		NodeID       sql.NullString `db:"node_id"`
		Resources    []byte         `db:"resources"`
		Container    []byte         `db:"container"`
		LLMReasoning sql.NullString `db:"llm_reasoning"`
	}

	query := `SELECT id, name, user_id, status, priority, queue, submitted_at,
	                 scheduled_at, started_at, completed_at, script, exit_code,
	                 node_id, resources, container, llm_reasoning
	          FROM jobs WHERE id = $1`

	err := s.db.GetContext(ctx, &job, query, req.JobId)
	if err != nil {
		return nil, fmt.Errorf("failed to get job: %w", err)
	}

	// Parse resources
	var resources map[string]interface{}
	json.Unmarshal(job.Resources, &resources)

	jobInfo := &pb.JobInfo{
		JobId:    job.ID,
		Name:     job.Name,
		UserId:   job.UserID,
		Status:   job.Status,
		Priority: job.Priority,
		Queue:    job.Queue,
		SubmittedAt: timestamppb.New(job.SubmittedAt),
		Script:   job.Script,
		Resources: &pb.ResourceRequirements{
			CpuCores:     int32(resources["cpu_cores"].(float64)),
			MemoryGb:     resources["memory_gb"].(float64),
			GpuCount:     int32(resources["gpu_count"].(float64)),
			GpuMemoryGb:  resources["gpu_memory_gb"].(float64),
			DiskGb:       resources["disk_gb"].(float64),
		},
	}

	if job.ScheduledAt.Valid {
		jobInfo.ScheduledAt = timestamppb.New(job.ScheduledAt.Time)
	}
	if job.StartedAt.Valid {
		jobInfo.StartedAt = timestamppb.New(job.StartedAt.Time)
	}
	if job.CompletedAt.Valid {
		jobInfo.CompletedAt = timestamppb.New(job.CompletedAt.Time)
	}
	if job.ExitCode.Valid {
		jobInfo.ExitCode = job.ExitCode.Int32
	}
	if job.NodeID.Valid {
		jobInfo.NodeId = job.NodeID.String
	}
	if job.LLMReasoning.Valid {
		jobInfo.LlmReasoning = job.LLMReasoning.String
	}

	return &pb.GetJobResponse{Job: jobInfo}, nil
}

// ListJobs lists jobs with optional filters
func (s *Server) ListJobs(ctx context.Context, req *pb.ListJobsRequest) (*pb.ListJobsResponse, error) {
	query := `SELECT id, name, user_id, status, priority, queue, submitted_at
	          FROM jobs WHERE 1=1`
	args := []interface{}{}
	argIdx := 1

	if req.Status != "" {
		query += fmt.Sprintf(" AND status = $%d", argIdx)
		args = append(args, req.Status)
		argIdx++
	}
	if req.UserId != "" {
		query += fmt.Sprintf(" AND user_id = $%d", argIdx)
		args = append(args, req.UserId)
		argIdx++
	}

	query += " ORDER BY submitted_at DESC"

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
		return nil, fmt.Errorf("failed to list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*pb.JobInfo
	for rows.Next() {
		var job struct {
			ID          string    `db:"id"`
			Name        string    `db:"name"`
			UserID      string    `db:"user_id"`
			Status      string    `db:"status"`
			Priority    string    `db:"priority"`
			Queue       string    `db:"queue"`
			SubmittedAt time.Time `db:"submitted_at"`
		}

		if err := rows.Scan(&job.ID, &job.Name, &job.UserID, &job.Status,
		                     &job.Priority, &job.Queue, &job.SubmittedAt); err != nil {
			continue
		}

		jobs = append(jobs, &pb.JobInfo{
			JobId:       job.ID,
			Name:        job.Name,
			UserId:      job.UserID,
			Status:      job.Status,
			Priority:    job.Priority,
			Queue:       job.Queue,
			SubmittedAt: timestamppb.New(job.SubmittedAt),
		})
	}

	return &pb.ListJobsResponse{
		Jobs:  jobs,
		Total: int32(len(jobs)),
	}, nil
}

// GetPendingJobs retrieves pending jobs for scheduling
func (s *Server) GetPendingJobs(ctx context.Context, req *pb.GetPendingJobsRequest) (*pb.GetPendingJobsResponse, error) {
	query := `SELECT id, name, user_id, status, priority, queue, submitted_at,
	                 script, resources
	          FROM jobs
	          WHERE status = $1
	          ORDER BY priority DESC, submitted_at ASC
	          LIMIT $2`

	rows, err := s.db.QueryContext(ctx, query, models.JobStatusPending, req.Limit)
	if err != nil {
		return nil, fmt.Errorf("failed to get pending jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*pb.JobInfo
	for rows.Next() {
		var job struct {
			ID          string    `db:"id"`
			Name        string    `db:"name"`
			UserID      string    `db:"user_id"`
			Status      string    `db:"status"`
			Priority    string    `db:"priority"`
			Queue       string    `db:"queue"`
			SubmittedAt time.Time `db:"submitted_at"`
			Script      string    `db:"script"`
			Resources   []byte    `db:"resources"`
		}

		if err := rows.Scan(&job.ID, &job.Name, &job.UserID, &job.Status,
		                     &job.Priority, &job.Queue, &job.SubmittedAt,
		                     &job.Script, &job.Resources); err != nil {
			continue
		}

		var resources map[string]interface{}
		json.Unmarshal(job.Resources, &resources)

		jobs = append(jobs, &pb.JobInfo{
			JobId:       job.ID,
			Name:        job.Name,
			UserId:      job.UserID,
			Status:      job.Status,
			Priority:    job.Priority,
			Queue:       job.Queue,
			SubmittedAt: timestamppb.New(job.SubmittedAt),
			Script:      job.Script,
			Resources: &pb.ResourceRequirements{
				CpuCores:    int32(resources["cpu_cores"].(float64)),
				MemoryGb:    resources["memory_gb"].(float64),
				GpuCount:    int32(resources["gpu_count"].(float64)),
				GpuMemoryGb: resources["gpu_memory_gb"].(float64),
				DiskGb:      resources["disk_gb"].(float64),
			},
		})
	}

	return &pb.GetPendingJobsResponse{Jobs: jobs}, nil
}

// UpdateJobStatus updates the status of a job
func (s *Server) UpdateJobStatus(ctx context.Context, req *pb.UpdateJobStatusRequest) (*pb.UpdateJobStatusResponse, error) {
	query := `UPDATE jobs SET status = $1, exit_code = $2, updated_at = $3 WHERE id = $4`

	var exitCode interface{}
	if req.ExitCode != 0 {
		exitCode = req.ExitCode
	}

	_, err := s.db.ExecContext(ctx, query, req.Status, exitCode, time.Now(), req.JobId)
	if err != nil {
		return nil, fmt.Errorf("failed to update job status: %w", err)
	}

	// Publish status update event
	event := models.JobEvent{
		EventID:   uuid.New().String(),
		EventType: fmt.Sprintf("job.%s", req.Status),
		JobID:     req.JobId,
		Timestamp: time.Now(),
	}
	s.msgbus.Publish(event.EventType, event)

	s.logger.Info("Job status updated",
		zap.String("job_id", req.JobId),
		zap.String("status", req.Status))

	return &pb.UpdateJobStatusResponse{Success: true}, nil
}

// CancelJob cancels a job
func (s *Server) CancelJob(ctx context.Context, req *pb.CancelJobRequest) (*pb.CancelJobResponse, error) {
	query := `UPDATE jobs SET status = $1, updated_at = $2 WHERE id = $3 AND status IN ($4, $5)`

	result, err := s.db.ExecContext(ctx, query, models.JobStatusCancelled, time.Now(),
		req.JobId, models.JobStatusPending, models.JobStatusScheduled)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel job: %w", err)
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return &pb.CancelJobResponse{
			Success: false,
			Message: "Job cannot be cancelled (may be running or already completed)",
		}, nil
	}

	s.logger.Info("Job cancelled", zap.String("job_id", req.JobId))

	return &pb.CancelJobResponse{
		Success: true,
		Message: "Job cancelled successfully",
	}, nil
}

// Close closes database and message bus connections
func (s *Server) Close() error {
	s.msgbus.Close()
	return s.db.Close()
}
