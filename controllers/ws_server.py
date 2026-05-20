import asyncio
import websockets
from logging_config import get_logger

logger = get_logger(__name__)


async def echo(websocket):
    async for message in websocket:
        logger.debug(f"Received message: {message}")
        await websocket.send(f"Echo: {message}")


async def main():
    async with websockets.serve(echo, "localhost", 8765):
        await asyncio.Future()  # run forever


asyncio.run(main())
