from user.v1.common import common_pb2

from ..delivery.grpc.user import UserClient


class IdentityService:
    def __init__(self, user_client: UserClient):
        self.user_client = user_client

    def get_or_create(self, telegram_user_id: int) -> None:
        self.user_client.get_or_create_identity(
            telegram_user_id=telegram_user_id,
            tenant_name=f"telegram-{telegram_user_id}",
            business_type=common_pb2.TENANT_BUSINESS_TYPE_OTHER,
        )
