import grpc

from simora_telegram.v1.user import (
    identity_pb2,
    identity_pb2_grpc,
)

from ...services.identity.models import (
    BUSINESS_TYPE_TO_PROTO,
    TelegramIdentityLookup,
    TelegramIdentityRegistration,
)


class IdentityClient:

    def __init__(
        self,
        address: str,
        telegram_service_api_key: str,
    ):
        self.channel = grpc.insecure_channel(address)

        if not telegram_service_api_key:
            raise ValueError(
                "TELEGRAM_SERVICE_API_KEY is not configured"
            )

        self.telegram_service_api_key = (
            telegram_service_api_key
        )

        self.stub = (
            identity_pb2_grpc.TelegramIdentityServiceStub(
                self.channel
            )
        )

    def resolve(
        self,
        identity: TelegramIdentityLookup,
    ):
        request = (
            identity_pb2.GetOrCreateIdentityRequest(
                telegram_user_id=identity.telegram_user_id,
            )
        )

        return self.stub.GetOrCreateIdentity(
            request,
            metadata=self._service_auth_metadata(),
        )

    def get_or_create(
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

        request = (
            identity_pb2.GetOrCreateIdentityRequest(
                telegram_user_id=identity.telegram_user_id,
                tenant_name=identity.tenant_name,
                business_type=proto_business_type,
            )
        )

        return self.stub.GetOrCreateIdentity(
            request,
            metadata=self._service_auth_metadata(),
        )

    def close(self):
        self.channel.close()

    def _service_auth_metadata(self):
        return (
            (
                "x-service-api-key",
                self.telegram_service_api_key,
            ),
        )