from pathlib import Path
import asyncio
import sys

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import get_logger

logger = get_logger(__name__)


async def echo(websocket):
    async for message in websocket:
        logger.debug(f"Received message: {message}")
        await websocket.send(f"Echo: {message}")


async def main():
    logger.info("Starting WebSocket server on localhost:8765")
    async with websockets.serve(echo, "localhost", 8765):
        await asyncio.Future()  # run forever


if __name__ == "__main__":
    from shared.logging_config import setup_logging

    setup_logging(log_file="logs/app.log")
    asyncio.run(main())
