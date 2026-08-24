from telegram import Update
from telegram.ext import ContextTypes

from ..getme.models import TelegramGetMeRequest
from ..getme.service import GetMeService

from .reply import main_panel

class PanelHandler:

    def __init__(
        self,
        getme_handler,
    ):
        self.getme_handler = getme_handler

    async def handle(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ) -> None:

        message = update.effective_message

        if message is None:
            return

        text = message.text

        if text == "🏢 Business":
            await self.getme_handler.handle(
                update,
                context,
            )
            return

        if text == "📦 Products":
            await message.reply_text(
                "📦 Products are not available yet.",
                reply_markup=main_panel(),
            )
            return

        if text == "💰 Costs":
            await message.reply_text(
                "💰 Costs are not available yet.",
                reply_markup=main_panel(),
            )
            return

        if text == "🧪 Simulation":
            await message.reply_text(
                "🧪 AI Simulation will be available soon.",
                reply_markup=main_panel(),
            )
            return

        if text == "💬 Support":
            await message.reply_text(
                "💬 Support",
                reply_markup=main_panel(),
            )
            return

        if text == "📰 News":
            await message.reply_text(
                "📰 News",
                reply_markup=main_panel(),
            )
            return