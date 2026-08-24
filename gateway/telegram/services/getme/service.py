from ...delivery.grpc.getme import GetMeClient


class GetMeService:

    def __init__(
        self,
        getme_client: GetMeClient,
    ):
        self.getme_client = getme_client

    def get_me(
        self,
        telegram_user_id: int,
    ):
        return self.getme_client.get_me(
            telegram_user_id
        )