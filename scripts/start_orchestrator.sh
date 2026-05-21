#!/bin/bash
set -e
cd "$(dirname "$0")/../orchestrator"
export NATS_URL="${NATS_URL:-nats://localhost:4222}"
export LOG_FILE="../logs/orchestrator.log"
../.venv/bin/pip install -q -r requirements.txt
../.venv/bin/python -m uvicorn api:app --host 0.0.0.0 --port 8000
