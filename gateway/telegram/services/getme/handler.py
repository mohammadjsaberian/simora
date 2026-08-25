from telegram import Update
from telegram.ext import ContextTypes

from ..identity.models import BUSINESS_TYPE_LABELS
from ..panel.reply import main_panel

from .service import GetMeService


class GetMeHandler:

    def __init__(
        self,
        service: GetMeService,
    ):
        self.service = service

    async def handle(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ) -> None:

        message = update.effective_message
        user = update.effective_user

        if message is None or user is None:
            return

        try:
            result = self.service.get_me(
                telegram_user_id=user.id,
            )

            await message.reply_text(
                self._format_business(result),
                reply_markup=main_panel(),
            )

        except Exception:
            await message.reply_text(
                "Unable to get your business information.",
                reply_markup=main_panel(),
            )
#TODO-> share function _format_business
    @staticmethod
    def _format_business(result) -> str:

        if result.tenant is None:
            return (
                "🏢 Business\n\n"
                "No business information found."
            )

        business_type = BUSINESS_TYPE_LABELS.get(
            result.tenant.business_type,
            "Unknown",
        )

        return (
            "🏢 Business\n\n"
            f"Name: {result.tenant.name}\n"
            f"Type: {business_type}"
        )