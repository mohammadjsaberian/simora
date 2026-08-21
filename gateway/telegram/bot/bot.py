from telegram.ext import (
    Application,
    CommandHandler,
    ConversationHandler,
    MessageHandler,
    filters,
)

from ..delivery.grpc.user import UserClient

from ..services.identity.handler import IdentityHandler
from ..services.identity.service import IdentityService
from ..services.identity.state import (
    TENANT_NAME,
    BUSINESS_TYPE,
)

from ..services.panel.handler import PanelHandler


def create_bot(
    token: str,
    user_client: UserClient,
) -> Application:

    if not token:
        raise ValueError(
            "TELEGRAM_BOT_TOKEN is not configured"
        )


    application = (
        Application
        .builder()
        .token(token)
        .build()
    )


    identity_service = IdentityService(
        user_client=user_client,
    )


    identity_handler = IdentityHandler(
        service=identity_service,
    )


    panel_handler = PanelHandler(
        user_client=user_client,
    )


    identity_conversation = ConversationHandler(
        entry_points=[
            CommandHandler(
                "start",
                identity_handler.start,
            ),
        ],

        states={

            TENANT_NAME: [
                MessageHandler(
                    filters.TEXT & ~filters.COMMAND,
                    identity_handler.tenant_name,
                ),
            ],


            BUSINESS_TYPE: [
                MessageHandler(
                    filters.TEXT & ~filters.COMMAND,
                    identity_handler.business_type,
                ),
            ],
        },


        fallbacks=[
            CommandHandler(
                "cancel",
                identity_handler.cancel,
            ),
        ],


        allow_reentry=True,
    )


    application.add_handler(
        identity_conversation
    )


    application.add_handler(
        MessageHandler(
            filters.TEXT & ~filters.COMMAND,
            panel_handler.handle,
        )
    )


    return application