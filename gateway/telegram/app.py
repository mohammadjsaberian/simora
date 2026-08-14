from telegram.ext import Application

from .bot.bot import create_bot
from .config import Config
from .delivery.grpc.user import UserClient


class TelegramGateway:

    def __init__(self, config: Config):
        self.config = config

        self.user_client = UserClient(
            config.USER_GRPC_ADDRESS
        )

        self.bot: Application = create_bot(
            config.TELEGRAM_BOT_TOKEN,
            self.user_client,
        )

    def run(self) -> None:
        self.bot.run_polling()