package models

import "time"

// NodeStatus represents the status of a node
type NodeStatus string

const (
	NodeStatusOnline  NodeStatus = "online"
	NodeStatusOffline NodeStatus = "offline"
	NodeStatusDraining NodeStatus = "draining"
)

// Node represents a compute node
type Node struct {
	ID               string                 `json:"id" db:"id"`
	Hostname         string                 `json:"hostname" db:"hostname"`
	IPAddress        string                 `json:"ip_address" db:"ip_address"`
	Status           NodeStatus             `json:"status" db:"status"`
	RegisteredAt     time.Time              `json:"registered_at" db:"registered_at"`
	LastHeartbeat    time.Time              `json:"last_heartbeat" db:"last_heartbeat"`
	Resources        map[string]interface{} `json:"resources" db:"resources"`
	Pool             string                 `json:"pool" db:"pool"`
	Labels           map[string]interface{} `json:"labels,omitempty" db:"labels"`
	ContainerRuntime string                 `json:"container_runtime" db:"container_runtime"`
	RunningJobs      int                    `json:"running_jobs" db:"running_jobs"`
	TotalJobsRun     int                    `json:"total_jobs_run" db:"total_jobs_run"`
	CreatedAt        time.Time              `json:"created_at" db:"created_at"`
	UpdatedAt        time.Time              `json:"updated_at" db:"updated_at"`
}
