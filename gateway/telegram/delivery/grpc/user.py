import grpc

from simora_telegram.v1.user import identity_pb2
from simora_telegram.v1.user import identity_pb2_grpc


class UserClient:

    def __init__(self, address: str):
        self.channel = grpc.insecure_channel(address)

        self.identity = identity_pb2_grpc.TelegramIdentityServiceStub(
            self.channel
        )

    def get_or_create_identity(
        self,
        telegram_user_id: int,
        tenant_name: str,
        business_type: int,
    ):
        request = identity_pb2.GetOrCreateIdentityRequest(
            telegram_user_id=telegram_user_id,
            tenant_name=tenant_name,
            business_type=business_type,
        )

        return self.identity.GetOrCreateIdentity(request)

    def close(self) -> None:
        self.channel.close()
