import os

from dotenv import load_dotenv


load_dotenv()


class Config:

    TELEGRAM_BOT_TOKEN = os.getenv("TELEGRAM_BOT_TOKEN")

    USER_GRPC_ADDRESS = os.getenv(
        "USER_GRPC_ADDRESS",
        "localhost:50051",
    )