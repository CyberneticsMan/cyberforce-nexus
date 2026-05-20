from enum import Enum
from dataclasses import dataclass
from typing import Optional
import json
from datetime import datetime


class MessageType(Enum):
    METRICS = "metrics"
    HEARTBEAT = "heartbeat"
    ERROR = "error"
    COMMAND = "command"


@dataclass
class MetricsPayload:
    cpu_percent: float
    memory_percent: float
    memory_available_mb: float
    timestamp: str
    agent_id: str

    def to_json(self) -> str:
        return json.dumps(
            {
                "type": MessageType.METRICS.value,
                "payload": {
                    "cpu_percent": self.cpu_percent,
                    "memory_percent": self.memory_percent,
                    "memory_available_mb": self.memory_available_mb,
                    "timestamp": self.timestamp,
                    "agent_id": self.agent_id,
                },
            }
        )

    @staticmethod
    def from_json(data: str) -> "MetricsPayload":
        obj = json.loads(data)
        p = obj["payload"]
        return MetricsPayload(
            cpu_percent=p["cpu_percent"],
            memory_percent=p["memory_percent"],
            memory_available_mb=p["memory_available_mb"],
            timestamp=p["timestamp"],
            agent_id=p["agent_id"],
        )
