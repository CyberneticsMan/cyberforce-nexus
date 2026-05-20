from pathlib import Path
import asyncio
import sys

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import setup_logging, get_logger

logger = get_logger(__name__)


async def hello():
    try:
        async with websockets.connect("ws://localhost:8765") as websocket:
            await websocket.send("Hello world!")
            response = await websocket.recv()
            logger.info(f"Received: {response}")
    except ConnectionRefusedError, OSError:
        logger.error("Failed to connect to WebSocket server")


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    asyncio.run(hello())
