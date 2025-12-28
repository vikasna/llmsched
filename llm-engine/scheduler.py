#!/usr/bin/env python3
"""
LLM-powered Job Scheduling Engine
Uses TinyLlama-1.1B to make intelligent scheduling decisions
"""

import asyncio
import json
import logging
import os
import sys
from datetime import datetime
from typing import Dict, List, Optional

import nats
import psycopg2
from psycopg2.extras import RealDictCursor
import torch
from transformers import AutoTokenizer, AutoModelForCausalLM

# Configure logging
logging.basicConfig(
    level=logging.INFO,
    format='%(asctime)s - %(name)s - %(levelname)s - %(message)s'
)
logger = logging.getLogger(__name__)


class LLMScheduler:
    """LLM-powered job scheduler using TinyLlama"""

    def __init__(self, config_path: str = "configs/llm-engine.yaml"):
        self.config = self._load_config(config_path)
        self.db_conn = None
        self.nats_client = None
        self.model = None
        self.tokenizer = None

    def _load_config(self, config_path: str) -> Dict:
        """Load configuration from YAML file"""
        # For simplicity, use environment variables for now
        return {
            "database": {
                "host": os.getenv("DB_HOST", "localhost"),
                "port": int(os.getenv("DB_PORT", "5432")),
                "user": os.getenv("DB_USER", "llmsched"),
                "password": os.getenv("DB_PASSWORD", "llmsched123"),
                "database": os.getenv("DB_NAME", "llmsched"),
            },
            "nats": {
                "url": os.getenv("NATS_URL", "nats://localhost:4222"),
            },
            "llm": {
                "model_name": os.getenv("LLM_MODEL", "TinyLlama/TinyLlama-1.1B-Chat-v1.0"),
                "device": "cuda" if torch.cuda.is_available() else "cpu",
                "max_new_tokens": 256,
                "temperature": 0.7,
            }
        }

    async def initialize(self):
        """Initialize database, NATS, and LLM model"""
        logger.info("Initializing LLM Scheduler...")

        # Connect to database
        self._connect_database()

        # Connect to NATS
        await self._connect_nats()

        # Load LLM model
        self._load_model()

        logger.info("LLM Scheduler initialized successfully")

    def _connect_database(self):
        """Connect to PostgreSQL database"""
        try:
            db_config = self.config["database"]
            self.db_conn = psycopg2.connect(
                host=db_config["host"],
                port=db_config["port"],
                user=db_config["user"],
                password=db_config["password"],
                database=db_config["database"],
                cursor_factory=RealDictCursor
            )
            logger.info("Connected to database")
        except Exception as e:
            logger.error(f"Failed to connect to database: {e}")
            raise

    async def _connect_nats(self):
        """Connect to NATS message bus"""
        try:
            self.nats_client = await nats.connect(self.config["nats"]["url"])
            logger.info("Connected to NATS")
        except Exception as e:
            logger.error(f"Failed to connect to NATS: {e}")
            raise

    def _load_model(self):
        """Load TinyLlama model and tokenizer"""
        try:
            model_name = self.config["llm"]["model_name"]
            device = self.config["llm"]["device"]

            logger.info(f"Loading model {model_name} on {device}...")

            self.tokenizer = AutoTokenizer.from_pretrained(model_name)
            self.model = AutoModelForCausalLM.from_pretrained(
                model_name,
                torch_dtype=torch.float16 if device == "cuda" else torch.float32,
                device_map="auto" if device == "cuda" else None
            )

            if device == "cpu":
                self.model = self.model.to(device)

            self.model.eval()
            logger.info(f"Model loaded successfully on {device}")
        except Exception as e:
            logger.error(f"Failed to load model: {e}")
            raise

    async def start(self):
        """Start the scheduler service"""
        logger.info("Starting LLM Scheduler service...")

        # Subscribe to job.submitted events
        await self.nats_client.subscribe("job.submitted", cb=self._handle_job_submitted)

        logger.info("LLM Scheduler is running. Waiting for jobs...")

        # Keep the service running
        try:
            while True:
                await asyncio.sleep(1)
        except KeyboardInterrupt:
            logger.info("Shutting down...")
            await self.cleanup()

    async def _handle_job_submitted(self, msg):
        """Handle job.submitted event"""
        try:
            event_data = json.loads(msg.data.decode())
            job_id = event_data.get("job_id")

            logger.info(f"Received job submission: {job_id}")

            # Schedule the job
            await self._schedule_job(job_id)

        except Exception as e:
            logger.error(f"Error handling job submission: {e}", exc_info=True)

    async def _schedule_job(self, job_id: str):
        """Schedule a job using LLM reasoning"""
        try:
            # Get job details
            job = self._get_job(job_id)
            if not job:
                logger.error(f"Job {job_id} not found")
                return

            # Get available nodes
            nodes = self._get_available_nodes(job)
            if not nodes:
                logger.warning(f"No available nodes for job {job_id}")
                return

            # Use LLM to select the best node
            selected_node, reasoning = self._llm_select_node(job, nodes)

            if selected_node:
                # Update job with scheduling decision
                self._update_job_schedule(job_id, selected_node["id"], reasoning)

                # Publish job.scheduled event
                await self._publish_scheduled(job_id, selected_node["id"])

                logger.info(f"Job {job_id} scheduled to node {selected_node['hostname']}")
            else:
                logger.warning(f"LLM could not select a node for job {job_id}")

        except Exception as e:
            logger.error(f"Error scheduling job {job_id}: {e}", exc_info=True)

    def _get_job(self, job_id: str) -> Optional[Dict]:
        """Get job details from database"""
        try:
            with self.db_conn.cursor() as cursor:
                cursor.execute("""
                    SELECT id, name, user_id, priority, queue, resources, script
                    FROM jobs WHERE id = %s
                """, (job_id,))
                return cursor.fetchone()
        except Exception as e:
            logger.error(f"Error getting job {job_id}: {e}")
            return None

    def _get_available_nodes(self, job: Dict) -> List[Dict]:
        """Get available nodes that can run the job"""
        try:
            resources = job["resources"]

            with self.db_conn.cursor() as cursor:
                cursor.execute("""
                    SELECT id, hostname, ip_address, pool, resources
                    FROM nodes
                    WHERE status = 'online'
                      AND (resources->>'available_cpu_cores')::int >= %s
                      AND (resources->>'available_memory_gb')::float >= %s
                      AND (resources->>'available_gpu_count')::int >= %s
                    ORDER BY running_jobs ASC
                    LIMIT 10
                """, (
                    resources.get("cpu_cores", 1),
                    resources.get("memory_gb", 1.0),
                    resources.get("gpu_count", 0)
                ))
                return cursor.fetchall()
        except Exception as e:
            logger.error(f"Error getting available nodes: {e}")
            return []

    def _llm_select_node(self, job: Dict, nodes: List[Dict]) -> tuple:
        """Use LLM to select the best node for the job"""
        try:
            # Prepare context for LLM
            prompt = self._build_scheduling_prompt(job, nodes)

            # Generate LLM response
            inputs = self.tokenizer(prompt, return_tensors="pt").to(self.model.device)

            with torch.no_grad():
                outputs = self.model.generate(
                    **inputs,
                    max_new_tokens=self.config["llm"]["max_new_tokens"],
                    temperature=self.config["llm"]["temperature"],
                    do_sample=True,
                    pad_token_id=self.tokenizer.eos_token_id
                )

            response = self.tokenizer.decode(outputs[0], skip_special_tokens=True)

            # Extract node selection from response
            selected_node, reasoning = self._parse_llm_response(response, nodes)

            return selected_node, reasoning

        except Exception as e:
            logger.error(f"Error in LLM selection: {e}")
            # Fallback to first available node
            return nodes[0] if nodes else None, "Fallback: selected first available node"

    def _build_scheduling_prompt(self, job: Dict, nodes: List[Dict]) -> str:
        """Build prompt for LLM scheduling decision"""
        resources = job["resources"]

        prompt = f"""<|system|>
You are an intelligent job scheduler. Your task is to select the best compute node for running a job.
</s>
<|user|>
Job Details:
- Name: {job['name']}
- Priority: {job['priority']}
- Queue: {job['queue']}
- Required CPU cores: {resources.get('cpu_cores', 'N/A')}
- Required Memory (GB): {resources.get('memory_gb', 'N/A')}
- Required GPUs: {resources.get('gpu_count', 0)}

Available Nodes:
"""

        for i, node in enumerate(nodes):
            node_res = node["resources"]
            prompt += f"""
{i+1}. {node['hostname']} (Pool: {node['pool']})
   - Available CPU cores: {node_res.get('available_cpu_cores', 'N/A')}
   - Available Memory (GB): {node_res.get('available_memory_gb', 'N/A')}
   - Available GPUs: {node_res.get('available_gpu_count', 0)}
"""

        prompt += """
Select the best node for this job. Respond with ONLY the node number (1, 2, 3, etc.) and a brief reason.
Format: Node X: [reason]
</s>
<|assistant|>
"""

        return prompt

    def _parse_llm_response(self, response: str, nodes: List[Dict]) -> tuple:
        """Parse LLM response to extract node selection"""
        try:
            # Extract the assistant's response
            if "<|assistant|>" in response:
                response = response.split("<|assistant|>")[-1].strip()

            # Look for "Node X:" pattern
            import re
            match = re.search(r'Node\s+(\d+):?\s*(.*)', response, re.IGNORECASE)

            if match:
                node_num = int(match.group(1))
                reasoning = match.group(2).strip() if match.group(2) else "LLM selection"

                if 1 <= node_num <= len(nodes):
                    return nodes[node_num - 1], reasoning

            # Fallback: select first node
            logger.warning(f"Could not parse LLM response: {response}")
            return nodes[0] if nodes else None, "Fallback: parsed response unclear"

        except Exception as e:
            logger.error(f"Error parsing LLM response: {e}")
            return nodes[0] if nodes else None, "Fallback: parsing error"

    def _update_job_schedule(self, job_id: str, node_id: str, reasoning: str):
        """Update job with scheduling decision"""
        try:
            with self.db_conn.cursor() as cursor:
                cursor.execute("""
                    UPDATE jobs
                    SET status = 'scheduled',
                        node_id = %s,
                        scheduled_at = %s,
                        llm_reasoning = %s
                    WHERE id = %s
                """, (node_id, datetime.now(), reasoning, job_id))
                self.db_conn.commit()
        except Exception as e:
            logger.error(f"Error updating job schedule: {e}")
            self.db_conn.rollback()

    async def _publish_scheduled(self, job_id: str, node_id: str):
        """Publish job.scheduled event"""
        try:
            event = {
                "job_id": job_id,
                "node_id": node_id,
                "timestamp": datetime.now().isoformat()
            }
            await self.nats_client.publish("job.scheduled", json.dumps(event).encode())
        except Exception as e:
            logger.error(f"Error publishing job.scheduled event: {e}")

    async def cleanup(self):
        """Cleanup resources"""
        if self.nats_client:
            await self.nats_client.close()
        if self.db_conn:
            self.db_conn.close()
        logger.info("Cleanup complete")


async def main():
    """Main entry point"""
    scheduler = LLMScheduler()
    await scheduler.initialize()
    await scheduler.start()


if __name__ == "__main__":
    try:
        asyncio.run(main())
    except KeyboardInterrupt:
        logger.info("Scheduler stopped by user")
    except Exception as e:
        logger.error(f"Fatal error: {e}", exc_info=True)
        sys.exit(1)
