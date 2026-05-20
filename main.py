from shared.logging_config import setup_logging, get_logger

logger = get_logger(__name__)


def main():
    logger.info("Hello from Cyberforce-Nexus!")


if __name__ == "__main__":
    setup_logging(log_file="logs/app.log")
    main()
