package gateway

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"go.uber.org/zap"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	pb "github.com/yourusername/llmsched/pkg/pb/api/v1"
	"github.com/yourusername/llmsched/pkg/config"
)

// Server implements the API Gateway HTTP server
type Server struct {
	httpServer  *http.Server
	logger      *zap.Logger
	jobClient   pb.JobServiceClient
	nodeClient  pb.NodeServiceClient
	jobConn     *grpc.ClientConn
	nodeConn    *grpc.ClientConn
}

// NewServer creates a new API gateway server
func NewServer(cfg *config.Config, logger *zap.Logger) (*Server, error) {
	// Connect to Job Queue Manager gRPC service
	jobConn, err := grpc.Dial("localhost:9091", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		return nil, fmt.Errorf("failed to connect to job queue manager: %w", err)
	}
	jobClient := pb.NewJobServiceClient(jobConn)

	// Connect to Resource Manager gRPC service
	nodeConn, err := grpc.Dial("localhost:9092", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		jobConn.Close()
		return nil, fmt.Errorf("failed to connect to resource manager: %w", err)
	}
	nodeClient := pb.NewNodeServiceClient(nodeConn)

	server := &Server{
		logger:     logger,
		jobClient:  jobClient,
		nodeClient: nodeClient,
		jobConn:    jobConn,
		nodeConn:   nodeConn,
	}

	// Set up HTTP routes
	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/jobs", server.handleJobs)
	mux.HandleFunc("/api/v1/jobs/", server.handleJob)
	mux.HandleFunc("/api/v1/nodes", server.handleNodes)
	mux.HandleFunc("/api/v1/nodes/", server.handleNode)
	mux.HandleFunc("/health", server.handleHealth)

	// Create HTTP server
	server.httpServer = &http.Server{
		Addr:         cfg.HTTP.Listen,
		Handler:      loggingMiddleware(logger, mux),
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
	}

	return server, nil
}

// Start starts the HTTP server
func (s *Server) Start() error {
	s.logger.Info("Starting API Gateway", zap.String("address", s.httpServer.Addr))
	return s.httpServer.ListenAndServe()
}

// Close closes the server connections
func (s *Server) Close() error {
	if s.jobConn != nil {
		s.jobConn.Close()
	}
	if s.nodeConn != nil {
		s.nodeConn.Close()
	}
	if s.httpServer != nil {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		return s.httpServer.Shutdown(ctx)
	}
	return nil
}

// handleJobs handles /api/v1/jobs endpoint (GET: list jobs, POST: submit job)
func (s *Server) handleJobs(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		s.listJobs(w, r)
	case http.MethodPost:
		s.submitJob(w, r)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// handleJob handles /api/v1/jobs/{id} endpoint (GET: get job, DELETE: cancel job)
func (s *Server) handleJob(w http.ResponseWriter, r *http.Request) {
	jobID := r.URL.Path[len("/api/v1/jobs/"):]
	if jobID == "" {
		http.Error(w, "Job ID required", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		s.getJob(w, r, jobID)
	case http.MethodDelete:
		s.cancelJob(w, r, jobID)
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

// submitJob handles job submission
func (s *Server) submitJob(w http.ResponseWriter, r *http.Request) {
	var req pb.SubmitJobRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.jobClient.SubmitJob(ctx, &req)
	if err != nil {
		s.logger.Error("Failed to submit job", zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to submit job: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// getJob handles getting a job by ID
func (s *Server) getJob(w http.ResponseWriter, r *http.Request, jobID string) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.jobClient.GetJob(ctx, &pb.GetJobRequest{JobId: jobID})
	if err != nil {
		s.logger.Error("Failed to get job", zap.String("job_id", jobID), zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to get job: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// listJobs handles listing jobs
func (s *Server) listJobs(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	userID := r.URL.Query().Get("user_id")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.jobClient.ListJobs(ctx, &pb.ListJobsRequest{
		Status: status,
		UserId: userID,
	})
	if err != nil {
		s.logger.Error("Failed to list jobs", zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to list jobs: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// cancelJob handles canceling a job
func (s *Server) cancelJob(w http.ResponseWriter, r *http.Request, jobID string) {
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.jobClient.CancelJob(ctx, &pb.CancelJobRequest{JobId: jobID})
	if err != nil {
		s.logger.Error("Failed to cancel job", zap.String("job_id", jobID), zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to cancel job: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleNodes handles /api/v1/nodes endpoint (GET: list nodes)
func (s *Server) handleNodes(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	status := r.URL.Query().Get("status")
	pool := r.URL.Query().Get("pool")

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.nodeClient.ListNodes(ctx, &pb.ListNodesRequest{
		Status: status,
		Pool:   pool,
	})
	if err != nil {
		s.logger.Error("Failed to list nodes", zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to list nodes: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleNode handles /api/v1/nodes/{id} endpoint (GET: get node)
func (s *Server) handleNode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	nodeID := r.URL.Path[len("/api/v1/nodes/"):]
	if nodeID == "" {
		http.Error(w, "Node ID required", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()

	resp, err := s.nodeClient.GetNode(ctx, &pb.GetNodeRequest{NodeId: nodeID})
	if err != nil {
		s.logger.Error("Failed to get node", zap.String("node_id", nodeID), zap.Error(err))
		http.Error(w, fmt.Sprintf("Failed to get node: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

// handleHealth handles /health endpoint
func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status": "healthy",
		"time":   time.Now().Format(time.RFC3339),
	})
}

// loggingMiddleware logs HTTP requests
func loggingMiddleware(logger *zap.Logger, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		logger.Info("HTTP request",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.String("remote_addr", r.RemoteAddr),
			zap.Duration("duration", time.Since(start)),
		)
	})
}
