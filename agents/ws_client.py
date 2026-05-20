import asyncio
import websockets
import logging
logging.basicConfig(level=logging.INFO)

async def hello():
    async with websockets.connect("ws://localhost:8765") as websocket:
        await websocket.send("Hello world!")
        response = await websocket.recv()
        logging.info(response)




asyncio.run(hello())
