from pathlib import Path
import asyncio
import sys
import psutil
import socket
from datetime import datetime

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

import websockets

from shared.logging_config import setup_logging, get_logger
from shared.shutdown import get_shutdown_manager
from shared.message_types import MetricsPayload

logger = get_logger(__name__)


async def check_metrics():
    """Example function to check system metrics."""
    cpu_usage = psutil.cpu_percent(interval=1)
    memory_info = psutil.virtual_memory()
    logger.info(f"CPU Usage: {cpu_usage}%")
    logger.info(f"Memory Usage: {memory_info.percent}%")


async def send_metrics_to_controller(websocket):
    """Collect and send system metrics to the controller."""
    shutdown_manager = get_shutdown_manager()
    while not shutdown_manager.is_shutting_down():
        try:
            metrics = MetricsPayload(
                cpu_percent=psutil.cpu_percent(interval=1),
                memory_percent=psutil.virtual_memory().percent,
                memory_available_mb=psutil.virtual_memory().available / (1024**2),
                timestamp=datetime.now().isoformat(),
                agent_id=socket.gethostname(),
            )
            await websocket.send(metrics.to_json())
            logger.info(
                f"Sent metrics: CPU={metrics.cpu_percent}%, Memory={metrics.memory_percent}%"
            )
            await asyncio.sleep(5)  # Send metrics every 5 seconds
        except Exception as e:
            logger.error(f"Error sending metrics: {e}")
            break


async def connect_and_send_metrics():
    """Connect to controller and send metrics."""
    try:
        async with websockets.connect("ws://localhost:8765") as websocket:
            logger.info("Connected to WebSocket server")
            await send_metrics_to_controller(websocket)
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
        # Run the metrics sender with shutdown monitoring
        shutdown_task = asyncio.create_task(shutdown_manager.wait_for_shutdown())
        metrics_task = asyncio.create_task(connect_and_send_metrics())

        # Wait for either metrics to complete or shutdown to be triggered
        done, pending = await asyncio.wait(
            [metrics_task, shutdown_task], return_when=asyncio.FIRST_COMPLETED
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
    asyncio.run(connect_and_send_metrics())
