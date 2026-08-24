from telegram.ext import Application

from .bot.bot import create_bot
from .config import Config
from .delivery.grpc.identity import IdentityClient
from .delivery.grpc.getme import GetMeClient


class TelegramGateway:

    def __init__(self, config: Config):
        self.config = config

        self.identity_client = IdentityClient(
            address=config.USER_GRPC_ADDRESS,
            telegram_service_api_key=config.TELEGRAM_SERVICE_API_KEY,
        )

        self.getme_client = GetMeClient(
            address=config.USER_GRPC_ADDRESS,
            telegram_service_api_key=config.TELEGRAM_SERVICE_API_KEY,
        )

        self.bot: Application = create_bot(
            token=config.TELEGRAM_BOT_TOKEN,
            identity_client=self.identity_client,
            getme_client=self.getme_client,
        )

    def run(self) -> None:
        self.bot.run_polling()

    def close(self) -> None:
        self.identity_client.close()
        self.getme_client.close()