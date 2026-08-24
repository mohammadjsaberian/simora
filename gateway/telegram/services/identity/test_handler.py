import grpc

from pydantic import ValidationError

from telegram import (
    InlineKeyboardButton,
    InlineKeyboardMarkup,
    Update,
)
from telegram.ext import (
    ContextTypes,
    ConversationHandler,
)

from ..panel.reply import main_panel

from .models import (
    BUSINESS_TYPE_BY_PROTO_VALUE,
    BUSINESS_TYPE_OPTIONS,
    BusinessNameInput,
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
)
from .service import IdentityService


TENANT_NAME, BUSINESS_TYPE = range(2)


class IdentityHandler:

    def __init__(
        self,
        service: IdentityService,
    ):
        self.service = service

    async def start(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ):
        user = update.effective_user
        message = update.effective_message

        if user is None or message is None:
            return ConversationHandler.END

        context.user_data.clear()

        try:
            session = self.service.resolve(
                TelegramIdentityLookup(
                    telegram_user_id=user.id,
                )
            )

            if not session.access_token:
                await message.reply_text(
                    "Unable to authenticate. Please try again."
                )
                return ConversationHandler.END

            context.user_data["access_token"] = session.access_token

            await message.reply_text(
                "Welcome back 👋",
                reply_markup=main_panel(),
            )

            return ConversationHandler.END

        except grpc.RpcError as error:
            if error.code() == grpc.StatusCode.NOT_FOUND:
                await message.reply_text(
                    "👋 Welcome to Simora!\n\n"
                    "Please enter your business name:"
                )

                return TENANT_NAME

            await message.reply_text(
                "Something went wrong."
            )

            return ConversationHandler.END

    async def tenant_name(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ):
        message = update.effective_message

        if message is None:
            return ConversationHandler.END

        try:
            name = BusinessNameInput(
                tenant_name=message.text or "",
            ).tenant_name

        except ValidationError:
            await message.reply_text(
                "Invalid business name."
            )

            return TENANT_NAME

        context.user_data["tenant_name"] = name

        keyboard = [
            [
                InlineKeyboardButton(
                    label,
                    callback_data=f"business:{value}",
                )
            ]
            for _, value, label in BUSINESS_TYPE_OPTIONS
        ]

        await message.reply_text(
            "Select your business type:",
            reply_markup=InlineKeyboardMarkup(keyboard),
        )

        return BUSINESS_TYPE

    async def business_type(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ):
        query = update.callback_query
        user = update.effective_user

        if query is None or user is None:
            return ConversationHandler.END

        await query.answer()

        data = query.data

        if not data:
            return ConversationHandler.END

        try:
            value = int(data.split(":", 1)[1])
        except (IndexError, ValueError):
            await query.message.reply_text(
                "Invalid business type."
            )
            return BUSINESS_TYPE

        business_type = BUSINESS_TYPE_BY_PROTO_VALUE.get(value)

        if business_type is None:
            await query.message.reply_text(
                "Invalid business type."
            )
            return BUSINESS_TYPE

        tenant_name = context.user_data.get("tenant_name")

        if not tenant_name:
            await query.message.reply_text(
                "Session expired. Please use /start again."
            )

            context.user_data.clear()

            return ConversationHandler.END

        try:
            session = self.service.get_or_create(
                TelegramIdentityRegistration(
                    telegram_user_id=user.id,
                    tenant_name=tenant_name,
                    business_type=business_type,
                )
            )

        except grpc.RpcError:
            await query.message.reply_text(
                "Something went wrong. Please use /start again."
            )

            context.user_data.clear()

            return ConversationHandler.END

        if not session.access_token:
            await query.message.reply_text(
                "Unable to authenticate. Please use /start again."
            )

            context.user_data.clear()

            return ConversationHandler.END

        context.user_data.clear()
        context.user_data["access_token"] = session.access_token

        await query.message.reply_text(
            "🎉 Business created",
            reply_markup=main_panel(),
        )

        return ConversationHandler.END