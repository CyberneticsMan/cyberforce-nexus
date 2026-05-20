from logging_config import setup_logging, get_logger

logger = get_logger(__name__)


def run_agent():
    logger.info("Starting WebSocket agent...")
    # The actual agent code is in ws_client.py
    import ws_client


def main():
    logger.info("Hello from Cyberforce-Nexus!")
    run_agent()


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    main()
