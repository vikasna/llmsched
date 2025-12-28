-- LLM Scheduler Database Schema
-- Version: 1.0

-- Jobs table
CREATE TABLE IF NOT EXISTS jobs (
    id VARCHAR(64) PRIMARY KEY,
    name VARCHAR(255) NOT NULL,
    user_id VARCHAR(64) NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'pending',
    priority VARCHAR(32) NOT NULL DEFAULT 'normal',
    queue VARCHAR(64) NOT NULL DEFAULT 'default',

    submitted_at TIMESTAMP NOT NULL DEFAULT NOW(),
    scheduled_at TIMESTAMP,
    started_at TIMESTAMP,
    completed_at TIMESTAMP,

    script TEXT NOT NULL,
    exit_code INTEGER,
    node_id VARCHAR(64),

    -- JSONB columns for complex data
    resources JSONB NOT NULL,
    container JSONB,
    environment JSONB,
    depends_on JSONB,

    -- Array job fields
    is_array BOOLEAN NOT NULL DEFAULT FALSE,
    array_spec JSONB,
    task_id INTEGER,
    parent_job_id VARCHAR(64),

    -- Metadata
    tags JSONB,
    metadata JSONB,

    -- Scheduling
    llm_reasoning TEXT,

    -- Retry
    retry_count INTEGER NOT NULL DEFAULT 0,
    max_retries INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes for jobs
CREATE INDEX IF NOT EXISTS idx_jobs_status ON jobs(status);
CREATE INDEX IF NOT EXISTS idx_jobs_user_id ON jobs(user_id);
CREATE INDEX IF NOT EXISTS idx_jobs_submitted_at ON jobs(submitted_at DESC);
CREATE INDEX IF NOT EXISTS idx_jobs_node_id ON jobs(node_id);
CREATE INDEX IF NOT EXISTS idx_jobs_queue ON jobs(queue);
CREATE INDEX IF NOT EXISTS idx_jobs_priority ON jobs(priority);

-- Nodes table
CREATE TABLE IF NOT EXISTS nodes (
    id VARCHAR(64) PRIMARY KEY,
    hostname VARCHAR(255) NOT NULL,
    ip_address VARCHAR(45) NOT NULL,

    status VARCHAR(32) NOT NULL DEFAULT 'offline',

    registered_at TIMESTAMP NOT NULL DEFAULT NOW(),
    last_heartbeat TIMESTAMP NOT NULL DEFAULT NOW(),
    last_status_change TIMESTAMP NOT NULL DEFAULT NOW(),

    -- Resources (JSONB for flexibility)
    resources JSONB NOT NULL,

    -- Pool
    pool VARCHAR(64) NOT NULL DEFAULT 'default',

    -- Capabilities
    capabilities JSONB,

    -- Container runtime
    container_runtime VARCHAR(32),

    -- Labels
    labels JSONB,

    -- Statistics
    running_jobs INTEGER NOT NULL DEFAULT 0,
    total_jobs_run INTEGER NOT NULL DEFAULT 0,
    successful_jobs INTEGER NOT NULL DEFAULT 0,
    failed_jobs INTEGER NOT NULL DEFAULT 0,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Unique constraint for nodes
ALTER TABLE nodes ADD CONSTRAINT nodes_hostname_unique UNIQUE (hostname);

-- Indexes for nodes
CREATE INDEX IF NOT EXISTS idx_nodes_status ON nodes(status);
CREATE INDEX IF NOT EXISTS idx_nodes_pool ON nodes(pool);
CREATE INDEX IF NOT EXISTS idx_nodes_last_heartbeat ON nodes(last_heartbeat);

-- Job logs table
CREATE TABLE IF NOT EXISTS job_logs (
    id BIGSERIAL PRIMARY KEY,
    job_id VARCHAR(64) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),
    level VARCHAR(16) NOT NULL DEFAULT 'info',
    message TEXT NOT NULL,

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes for job_logs
CREATE INDEX IF NOT EXISTS idx_job_logs_job_id ON job_logs(job_id, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_job_logs_timestamp ON job_logs(timestamp DESC);

-- Job dependencies table
CREATE TABLE IF NOT EXISTS job_dependencies (
    job_id VARCHAR(64) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    depends_on_job_id VARCHAR(64) NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,

    created_at TIMESTAMP NOT NULL DEFAULT NOW(),

    PRIMARY KEY (job_id, depends_on_job_id)
);

-- Indexes for job_dependencies
CREATE INDEX IF NOT EXISTS idx_job_dependencies_job_id ON job_dependencies(job_id);
CREATE INDEX IF NOT EXISTS idx_job_dependencies_depends_on ON job_dependencies(depends_on_job_id);

-- Scheduling events table (for analytics)
CREATE TABLE IF NOT EXISTS scheduling_events (
    id BIGSERIAL PRIMARY KEY,
    job_id VARCHAR(64) NOT NULL,
    event_type VARCHAR(32) NOT NULL,
    node_id VARCHAR(64),
    reasoning TEXT,
    confidence DOUBLE PRECISION,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),

    metadata JSONB,

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes for scheduling_events
CREATE INDEX IF NOT EXISTS idx_scheduling_events_job_id ON scheduling_events(job_id);
CREATE INDEX IF NOT EXISTS idx_scheduling_events_timestamp ON scheduling_events(timestamp DESC);

-- Metrics table (for system metrics)
CREATE TABLE IF NOT EXISTS metrics (
    id BIGSERIAL PRIMARY KEY,
    metric_name VARCHAR(128) NOT NULL,
    metric_value DOUBLE PRECISION NOT NULL,
    labels JSONB,
    timestamp TIMESTAMP NOT NULL DEFAULT NOW(),

    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

-- Indexes for metrics
CREATE INDEX IF NOT EXISTS idx_metrics_name_timestamp ON metrics(metric_name, timestamp DESC);
CREATE INDEX IF NOT EXISTS idx_metrics_timestamp ON metrics(timestamp DESC);

-- Function to update updated_at timestamp
CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

-- Triggers for updated_at
CREATE TRIGGER update_jobs_updated_at BEFORE UPDATE ON jobs
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

CREATE TRIGGER update_nodes_updated_at BEFORE UPDATE ON nodes
    FOR EACH ROW EXECUTE FUNCTION update_updated_at_column();

-- Insert sample data for testing (optional)
-- Uncomment to add test data
/*
INSERT INTO nodes (id, hostname, ip_address, status, resources, pool, container_runtime) VALUES
('node-1', 'worker-1', '192.168.1.10', 'online',
 '{"total_cpu_cores": 8, "total_memory_gb": 16, "total_gpu_count": 0, "available_cpu_cores": 8, "available_memory_gb": 16, "available_gpu_count": 0}'::jsonb,
 'default', 'docker'),
('node-2', 'worker-2', '192.168.1.11', 'online',
 '{"total_cpu_cores": 16, "total_memory_gb": 32, "total_gpu_count": 1, "available_cpu_cores": 16, "available_memory_gb": 32, "available_gpu_count": 1}'::jsonb,
 'default', 'docker');
*/

-- Grant permissions
GRANT ALL PRIVILEGES ON ALL TABLES IN SCHEMA public TO llmsched;
GRANT ALL PRIVILEGES ON ALL SEQUENCES IN SCHEMA public TO llmsched;

-- Display schema version
SELECT 'LLM Scheduler Database Schema v1.0 initialized successfully' AS status;
