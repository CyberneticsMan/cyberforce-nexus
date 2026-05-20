from pathlib import Path
import asyncio
import sys

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import get_logger
from shared.shutdown import get_shutdown_manager

logger = get_logger(__name__)


async def echo(websocket):
    try:
        async for message in websocket:
            logger.debug(f"Received message: {message}")
            await websocket.send(f"Echo: {message}")
    except asyncio.CancelledError:
        logger.debug(f"Echo handler cancelled for {websocket.remote_address}")
        raise
    except Exception as e:
        logger.debug(f"Echo handler error: {e}")


async def main():
    logger.info("Starting WebSocket server on localhost:8765")
    shutdown_manager = get_shutdown_manager()

    async with websockets.serve(echo, "localhost", 8765) as server:
        logger.info("WebSocket server started successfully")

        try:
            # Wait for shutdown signal
            await shutdown_manager.wait_for_shutdown()
        except asyncio.CancelledError:
            logger.info("WebSocket server shutdown cancelled")
            raise
        finally:
            # Close all active connections
            logger.info("Closing active WebSocket connections...")



if __name__ == "__main__":
    from shared.logging_config import setup_logging

    setup_logging(log_file="logs/app.log")
    asyncio.run(main())
