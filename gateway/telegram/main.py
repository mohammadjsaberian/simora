import logging
import sys
from pathlib import Path


# Generated protobuf packages live here.
PROTO_PATH = (
    Path(__file__).resolve().parent
    / "contract"
    / "proto"
)

sys.path.insert(0, str(PROTO_PATH))


from .app import TelegramGateway
from .config import Config


logging.basicConfig(
    level=logging.INFO,
    format="%(asctime)s | %(levelname)s | %(name)s | %(message)s",
)


def main() -> None:
    logging.info("Starting Telegram Gateway...")

    config = Config()

    gateway = TelegramGateway(config)

    gateway.run()


if __name__ == "__main__":
    main()