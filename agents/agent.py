from pathlib import Path
import sys
import asyncio

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

from shared.logging_config import setup_logging, get_logger
from shared.shutdown import initialize_shutdown_manager

logger = get_logger(__name__)


async def run_agent_async():
    logger.info("Starting WebSocket agent...")
    # The actual client code is in ws_client.py
    from agents import ws_client

    await ws_client.client_with_shutdown()


def run_agent():
    shutdown_manager = initialize_shutdown_manager(timeout=5.0)

    try:
        loop = asyncio.new_event_loop()
        asyncio.set_event_loop(loop)

        # Register signal handlers for graceful shutdown
        shutdown_manager.register_signal_handlers(loop)

        # Run the agent
        loop.run_until_complete(run_agent_async())
    except KeyboardInterrupt:
        logger.info("Keyboard interrupt received")
    except Exception as e:
        logger.error(f"Error in agent: {e}", exc_info=True)
    finally:
        logger.info("Closing event loop...")
        loop.close()
        logger.info("Goodbye!")


def main():
    logger.info("Hello from Cyberforce-Nexus!")
    run_agent()


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    main()
