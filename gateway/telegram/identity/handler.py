from telegram import Update
from telegram.ext import ContextTypes

from ..delivery.grpc.user import UserClient
from .service import IdentityService


class IdentityHandler:
    def __init__(self, user_client: UserClient):
        self.service = IdentityService(user_client)

    async def start(
        self,
        update: Update,
        _: ContextTypes.DEFAULT_TYPE,
    ) -> None:
        user = update.effective_user
        if user is None:
            return

        self.service.get_or_create(user.id)
        if update.effective_message is not None:
            await update.effective_message.reply_text("Welcome to Simora.")
