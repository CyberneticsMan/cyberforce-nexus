from pathlib import Path
import asyncio
import sys
import json

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import get_logger
from shared.shutdown import get_shutdown_manager
from shared.message_types import MessageType, MetricsPayload

logger = get_logger(__name__)


async def handle_client(websocket):
    """Handle incoming client connections and messages."""
    agent_id = None
    try:
        async for message in websocket:
            try:
                data = json.loads(message)
                msg_type = data.get("type")

                if msg_type == MessageType.METRICS.value:
                    metrics = MetricsPayload.from_json(message)
                    agent_id = metrics.agent_id
                    logger.info(
                        f"Agent '{agent_id}' - CPU: {metrics.cpu_percent}%, "
                        f"Memory: {metrics.memory_percent}%, "
                        f"Available: {metrics.memory_available_mb:.1f} MB"
                    )
                    # Optionally send acknowledgment
                    await websocket.send(
                        json.dumps({"type": "ack", "status": "metrics received"})
                    )
                else:
                    logger.debug(f"Received unknown message type: {msg_type}")

            except json.JSONDecodeError as e:
                logger.error(f"Failed to parse message: {e}")
            except Exception as e:
                logger.error(f"Error processing message: {e}")

    except asyncio.CancelledError:
        logger.debug(f"Handler cancelled for {websocket.remote_address}")
        raise
    except Exception as e:
        logger.debug(f"Handler error: {e}")
    finally:
        if agent_id:
            logger.info(f"Agent '{agent_id}' disconnected")


async def main():
    logger.info("Starting WebSocket server on localhost:8765")
    shutdown_manager = get_shutdown_manager()

    async with websockets.serve(handle_client, "localhost", 8765) as server:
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
