import asyncio
import signal
from typing import Callable, Optional, List
from pathlib import Path
import sys

PROJECT_ROOT = Path(__file__).resolve().parents[1]
if str(PROJECT_ROOT) not in sys.path:
    sys.path.insert(0, str(PROJECT_ROOT))

from shared.logging_config import get_logger

logger = get_logger(__name__)


class ShutdownManager:
    """Manages graceful shutdown across the application."""

    def __init__(self, timeout: float = 5.0):
        """
        Initialize the shutdown manager.

        Args:
            timeout: Maximum time to wait for graceful shutdown (seconds)
        """
        self.shutdown_event = asyncio.Event()
        self.timeout = timeout
        self._tasks: List[asyncio.Task] = []
        self._shutdown_callbacks: List[Callable] = []

    def register_signal_handlers(self, loop: asyncio.AbstractEventLoop):
        """Register signal handlers for graceful shutdown."""

        def signal_handler(signame: str):
            logger.info(f"Received {signame}, initiating graceful shutdown...")
            asyncio.create_task(self.trigger_shutdown())

        for sig in (signal.SIGTERM, signal.SIGINT):
            loop.add_signal_handler(sig, signal_handler, sig.name)

    async def trigger_shutdown(self):
        """Trigger graceful shutdown by setting the shutdown event."""
        if not self.shutdown_event.is_set():
            self.shutdown_event.set()
            logger.info("Shutdown event triggered, calling registered callbacks...")

            # Call all shutdown callbacks
            for callback in self._shutdown_callbacks:
                try:
                    if asyncio.iscoroutinefunction(callback):
                        await callback()
                    else:
                        callback()
                except Exception as e:
                    logger.error(f"Error in shutdown callback: {e}")

    def register_shutdown_callback(self, callback: Callable):
        """Register a callback to be called during shutdown."""
        self._shutdown_callbacks.append(callback)

    def register_task(self, task: asyncio.Task):
        """Register a task to be cancelled during shutdown."""
        self._tasks.append(task)

    def is_shutting_down(self) -> bool:
        """Check if shutdown has been triggered."""
        return self.shutdown_event.is_set()

    async def wait_for_shutdown(self):
        """Wait for the shutdown event to be set."""
        await self.shutdown_event.wait()

    async def cancel_all_tasks(self):
        """Cancel all registered tasks gracefully."""
        if not self._tasks:
            return

        logger.info(f"Cancelling {len(self._tasks)} registered tasks...")
        for task in self._tasks:
            if not task.done():
                task.cancel()

        # Wait for all tasks to complete or timeout
        try:
            await asyncio.wait_for(
                asyncio.gather(*self._tasks, return_exceptions=True),
                timeout=self.timeout,
            )
        except asyncio.TimeoutError:
            logger.warning(
                f"Some tasks did not complete within {self.timeout}s timeout"
            )

        # Log any task exceptions
        for i, task in enumerate(self._tasks):
            if task.done() and task.exception():
                try:
                    task.result()
                except asyncio.CancelledError:
                    pass  # Expected for cancelled tasks
                except Exception as e:
                    logger.debug(f"Task {i} exception: {e}")


# Global shutdown manager instance
_shutdown_manager: Optional[ShutdownManager] = None


def get_shutdown_manager() -> ShutdownManager:
    """Get the global shutdown manager instance."""
    global _shutdown_manager
    if _shutdown_manager is None:
        _shutdown_manager = ShutdownManager()
    return _shutdown_manager


def initialize_shutdown_manager(timeout: float = 5.0) -> ShutdownManager:
    """Initialize the global shutdown manager."""
    global _shutdown_manager
    _shutdown_manager = ShutdownManager(timeout=timeout)
    return _shutdown_manager
