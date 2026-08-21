import grpc

from simora_telegram.v1.user import identity_pb2
from simora_telegram.v1.user import identity_pb2_grpc

from user.v1.getme import getme_pb2
from user.v1.getme import getme_pb2_grpc

from ...services.identity.models import (
    BUSINESS_TYPE_TO_PROTO,
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
)


class UserClient:

    def __init__(
        self,
        address: str,
    ):

        self.channel = grpc.insecure_channel(
            address
        )


        self.identity = (
            identity_pb2_grpc.TelegramIdentityServiceStub(
                self.channel
            )
        )


        self.getme = (
            getme_pb2_grpc.GetMeServiceStub(
                self.channel
            )
        )



    def resolve_identity(
        self,
        identity: TelegramIdentityLookup,
    ):

        request = identity_pb2.GetOrCreateIdentityRequest(
            telegram_user_id=identity.telegram_user_id,
        )


        return self.identity.GetOrCreateIdentity(
            request
        )



    def get_or_create_identity(
        self,
        identity: TelegramIdentityRegistration,
    ):

        proto_business_type = (
            BUSINESS_TYPE_TO_PROTO.get(
                identity.business_type
            )
        )


        if proto_business_type is None:

            raise ValueError(
                f"Unsupported business type: "
                f"{identity.business_type}"
            )


        request = identity_pb2.GetOrCreateIdentityRequest(
            telegram_user_id=identity.telegram_user_id,
            tenant_name=identity.tenant_name,
            business_type=proto_business_type,
        )


        return self.identity.GetOrCreateIdentity(
            request
        )



    def get_me(
        self,
        access_token: str,
    ):

        request = getme_pb2.GetMeRequest()


        metadata = (
            (
                "authorization",
                f"Bearer {access_token}",
            ),
        )


        return self.getme.GetMe(
            request,
            metadata=metadata,
        )



    def close(self):

        self.channel.close()