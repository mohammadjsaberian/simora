from telegram.ext import Application, CommandHandler

from ..identity.handler import IdentityHandler
from ..delivery.grpc.user import UserClient


def create_bot(token: str, user_client: UserClient) -> Application:
    if not token:
        raise ValueError("TELEGRAM_BOT_TOKEN is not configured")

    application = Application.builder().token(token).build()
    identity_handler = IdentityHandler(user_client)
    application.add_handler(CommandHandler("start", identity_handler.start))
    return application
