import grpc

from simora_telegram.v1.user import (
    getme_pb2,
    getme_pb2_grpc,
)


class GetMeClient:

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
            getme_pb2_grpc.TelegramGetMeServiceStub(
                self.channel
            )
        )

    def get_me(
        self,
        telegram_user_id: int,
    ):
        request = getme_pb2.GetMeRequest(
            telegram_user_id=telegram_user_id,
        )

        return self.stub.GetMe(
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