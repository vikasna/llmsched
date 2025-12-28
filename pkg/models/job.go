package models

import "time"

// JobStatus represents the status of a job
type JobStatus string

const (
	JobStatusPending   JobStatus = "pending"
	JobStatusScheduled JobStatus = "scheduled"
	JobStatusRunning   JobStatus = "running"
	JobStatusCompleted JobStatus = "completed"
	JobStatusFailed    JobStatus = "failed"
	JobStatusCancelled JobStatus = "cancelled"
)

// JobPriority represents the priority of a job
type JobPriority string

const (
	JobPriorityLow    JobPriority = "low"
	JobPriorityNormal JobPriority = "normal"
	JobPriorityHigh   JobPriority = "high"
	JobPriorityUrgent JobPriority = "urgent"
)

// Job represents a job in the system
type Job struct {
	ID           string                 `json:"id" db:"id"`
	Name         string                 `json:"name" db:"name"`
	UserID       string                 `json:"user_id" db:"user_id"`
	Status       JobStatus              `json:"status" db:"status"`
	Priority     JobPriority            `json:"priority" db:"priority"`
	Queue        string                 `json:"queue" db:"queue"`
	SubmittedAt  time.Time              `json:"submitted_at" db:"submitted_at"`
	ScheduledAt  *time.Time             `json:"scheduled_at,omitempty" db:"scheduled_at"`
	StartedAt    *time.Time             `json:"started_at,omitempty" db:"started_at"`
	CompletedAt  *time.Time             `json:"completed_at,omitempty" db:"completed_at"`
	Script       string                 `json:"script" db:"script"`
	ExitCode     *int                   `json:"exit_code,omitempty" db:"exit_code"`
	NodeID       string                 `json:"node_id,omitempty" db:"node_id"`
	Resources    map[string]interface{} `json:"resources" db:"resources"`
	Container    map[string]interface{} `json:"container,omitempty" db:"container"`
	Environment  map[string]interface{} `json:"environment,omitempty" db:"environment"`
	LLMReasoning string                 `json:"llm_reasoning,omitempty" db:"llm_reasoning"`
	CreatedAt    time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at" db:"updated_at"`
}

// JobEvent represents a job lifecycle event
type JobEvent struct {
	EventID   string                 `json:"event_id"`
	EventType string                 `json:"event_type"`
	JobID     string                 `json:"job_id"`
	Timestamp time.Time              `json:"timestamp"`
	UserID    string                 `json:"user_id"`
	Metadata  map[string]interface{} `json:"metadata,omitempty"`
}
