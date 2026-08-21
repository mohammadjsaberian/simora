from telegram import Update
from telegram.ext import ContextTypes

from .reply import main_panel


class PanelHandler:

    def __init__(
        self,
        user_client,
    ):
        self.user_client = user_client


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
            await self._business_menu(
                message,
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


    async def _business_menu(
        self,
        message,
    ) -> None:

        await message.reply_text(
            "🏢 Business\n\n"
            "Choose an option:",
            reply_markup=main_panel(),
        )