import os
from contextlib import asynccontextmanager
from typing import Any, Dict, Optional

from fastapi import FastAPI, HTTPException
from pydantic import BaseModel, Field

from orchestrator.core import AgentOrchestrator

orch: Optional[AgentOrchestrator] = None


class TaskRequest(BaseModel):
    type: str = Field(
        ...,
        description="Тип задачи: warehouse.receiving | placement | picking | inventory",
        examples=["warehouse.receiving"],
    )
    payload: Dict[str, Any] = Field(default_factory=dict)
    timeout: int = Field(default=30, ge=5, le=120)


@asynccontextmanager
async def lifespan(app: FastAPI):
    global orch
    orch = AgentOrchestrator()
    await orch.connect()
    yield
    if orch:
        await orch.close()


app = FastAPI(
    title="MAS Warehouse API",
    description="REST API для мультиагентной системы склада (вариант 3)",
    version="1.0.0",
    lifespan=lifespan,
)


@app.get("/health")
async def health():
    return {"status": "ok", "service": "warehouse-mas"}


@app.get("/metrics")
async def metrics():
    if not orch:
        raise HTTPException(503, "Оркестратор не инициализирован")
    return orch.metrics()


@app.post("/tasks")
async def create_task(req: TaskRequest):
    if not orch:
        raise HTTPException(503, "Оркестратор не инициализирован")
    try:
        result = await orch.send_task(req.type, req.payload, timeout=req.timeout)
        return {"success": result.get("success", True), "result": result}
    except TimeoutError as e:
        raise HTTPException(504, str(e))
    except Exception as e:
        raise HTTPException(500, str(e))


if __name__ == "__main__":
    import uvicorn

    port = int(os.getenv("API_PORT", "8000"))
    uvicorn.run("api:app", host="0.0.0.0", port=port, reload=False)
