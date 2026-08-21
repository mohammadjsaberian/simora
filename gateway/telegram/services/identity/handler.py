import grpc

from pydantic import ValidationError

from telegram import Update
from telegram.ext import (
    ContextTypes,
    ConversationHandler,
)

from ..panel.reply import (
    main_panel,
    business_type_panel,
)

from .models import (
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
    BusinessNameInput,
    BusinessType,
)

from .service import IdentityService
from .state import (
    TENANT_NAME,
    BUSINESS_TYPE,
)


BUSINESS_TYPE_BY_TEXT = {
    "🛒 E-commerce": BusinessType.ECOMMERCE,
    "🛍 Retail": BusinessType.RETAIL,
    "🍽 Food & Beverage": BusinessType.FOOD_AND_BEVERAGE,
    "👕 Clothing": BusinessType.CLOTHING,
    "💰 Finance": BusinessType.FINANCE,
    "🛡 Insurance": BusinessType.INSURANCE,
    "🎓 Education": BusinessType.EDUCATION,
    "🏥 Healthcare": BusinessType.HEALTHCARE,
    "🎮 Gaming": BusinessType.GAMING,
    "🎬 Media": BusinessType.MEDIA,
    "📦 Other": BusinessType.OTHER,
}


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

        message = update.effective_message
        user = update.effective_user

        if message is None or user is None:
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


            context.user_data["access_token"] = (
                session.access_token
            )


            await message.reply_text(
                "👋 Welcome back to Simora!",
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
                "Something went wrong. Please use /start again."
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

            tenant_name = BusinessNameInput(
                tenant_name=message.text or "",
            ).tenant_name


        except ValidationError:

            await message.reply_text(
                "Please enter a valid business name."
            )

            return TENANT_NAME



        context.user_data["tenant_name"] = tenant_name


        await message.reply_text(
            "Great 👍\n\n"
            "What type of business do you have?",
            reply_markup=business_type_panel(),
        )


        return BUSINESS_TYPE



    async def business_type(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ):

        message = update.effective_message
        user = update.effective_user


        if message is None or user is None:
            return ConversationHandler.END


        business_type = BUSINESS_TYPE_BY_TEXT.get(
            message.text
        )


        if business_type is None:

            await message.reply_text(
                "Please select a valid business type.",
                reply_markup=business_type_panel(),
            )

            return BUSINESS_TYPE



        tenant_name = context.user_data.get(
            "tenant_name"
        )


        if not tenant_name:

            await message.reply_text(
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


        except grpc.RpcError as error:

            await message.reply_text(
                self._grpc_error_message(error)
            )

            context.user_data.clear()

            await message.reply_text(
                "Please use /start to try again."
            )

            return ConversationHandler.END



        if not session.access_token:

            await message.reply_text(
                "Unable to authenticate. Please use /start again."
            )

            context.user_data.clear()

            return ConversationHandler.END



        context.user_data.clear()

        context.user_data["access_token"] = (
            session.access_token
        )


        await message.reply_text(
            "🎉 Your business has been created successfully.",
            reply_markup=main_panel(),
        )


        return ConversationHandler.END



    async def cancel(
        self,
        update: Update,
        context: ContextTypes.DEFAULT_TYPE,
    ):

        message = update.effective_message

        if message is not None:
            await message.reply_text(
                "❌ Operation cancelled."
            )


        context.user_data.clear()

        return ConversationHandler.END



    @staticmethod
    def _grpc_error_message(
        error: grpc.RpcError,
    ) -> str:

        messages = {
            grpc.StatusCode.ALREADY_EXISTS:
                "This business already exists.",

            grpc.StatusCode.INVALID_ARGUMENT:
                "Invalid information.",

            grpc.StatusCode.UNAVAILABLE:
                "Service unavailable.",
        }


        return messages.get(
            error.code(),
            "Something went wrong. Please try again later.",
        )