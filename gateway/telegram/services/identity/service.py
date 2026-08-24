from ...delivery.grpc.identity import IdentityClient

from .models import (
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
)


class IdentityService:

    def __init__(
        self,
        identity_client: IdentityClient,
    ):
        self.identity_client = identity_client

    def resolve(
        self,
        identity: TelegramIdentityLookup,
    ):
        return self.identity_client.resolve(
            identity
        )

    def get_or_create(
        self,
        identity: TelegramIdentityRegistration,
    ):
        return self.identity_client.get_or_create(
            identity
        )