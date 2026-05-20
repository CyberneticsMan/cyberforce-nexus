from pathlib import Path
import asyncio
import sys

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import setup_logging, get_logger
from shared.shutdown import get_shutdown_manager

logger = get_logger(__name__)


async def hello():
    try:
        async with websockets.connect("ws://localhost:8765") as websocket:
            await websocket.send("Hello world!")
            response = await websocket.recv()
            logger.info(f"Received: {response}")
    except (ConnectionRefusedError, OSError) as e:
        logger.error(f"Failed to connect to WebSocket server: {e}")
    except asyncio.CancelledError:
        logger.info("WebSocket client cancelled")
        raise
    except Exception as e:
        logger.error(f"WebSocket client error: {e}")


async def client_with_shutdown():
    """Run client with graceful shutdown support."""
    shutdown_manager = get_shutdown_manager()
    
    try:
        # Run the hello coroutine with shutdown monitoring
        shutdown_task = asyncio.create_task(shutdown_manager.wait_for_shutdown())
        hello_task = asyncio.create_task(hello())
        
        # Wait for either hello to complete or shutdown to be triggered
        done, pending = await asyncio.wait(
            [hello_task, shutdown_task],
            return_when=asyncio.FIRST_COMPLETED
        )
        
        # Cancel pending tasks
        for task in pending:
            task.cancel()
            try:
                await task
            except asyncio.CancelledError:
                pass
    except Exception as e:
        logger.error(f"Error in client with shutdown: {e}")


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    asyncio.run(hello())
