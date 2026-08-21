from ...delivery.grpc.user import UserClient

from .models import (
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
)


class IdentityService:

    def __init__(
        self,
        user_client: UserClient,
    ):
        self.user_client = user_client


    def resolve(
        self,
        identity: TelegramIdentityLookup,
    ):
        return self.user_client.resolve_identity(
            identity
        )


    def get_or_create(
        self,
        identity: TelegramIdentityRegistration,
    ):
        return self.user_client.get_or_create_identity(
            identity
        )


    def get_me(
        self,
        token: str,
    ):
        return self.user_client.get_me(
            token
        )