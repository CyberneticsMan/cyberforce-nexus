from shared.logging_config import setup_logging, get_logger

logger = get_logger(__name__)


def run_controller():
    logger.info("Starting WebSocket server...")
    # The actual server code is in ws_server.py
    import ws_server


def main():
    logger.info("Hello from Cyberforce-Nexus!")
    run_controller()


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    main()
