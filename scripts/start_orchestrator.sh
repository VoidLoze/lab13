#!/bin/bash
set -e
cd "$(dirname "$0")/../orchestrator"
export NATS_URL="${NATS_URL:-nats://localhost:4222}"
export LOG_FILE="../logs/orchestrator.log"

if [[ -n "$VIRTUAL_ENV" ]]; then
  PYTHON="$VIRTUAL_ENV/bin/python"
elif command -v python3 >/dev/null 2>&1; then
  PYTHON=python3
else
  PYTHON=python
fi

"$PYTHON" -m pip install -q -r requirements.txt
"$PYTHON" -m uvicorn api:app --host 0.0.0.0 --port 8000
