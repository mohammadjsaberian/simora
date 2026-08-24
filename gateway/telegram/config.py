from pathlib import Path

import yaml


class Config:

    def __init__(self):
        project_root = (
            Path(__file__).resolve()
            .parents[2]
        )

        config_path = (
            project_root
            / "env"
            / "telegram.yml"
        )

        with config_path.open(
            "r",
            encoding="utf-8",
        ) as file:
            config = yaml.safe_load(file)

        telegram = config["telegram"]

        self.TELEGRAM_BOT_TOKEN = telegram["bot_token"]

        self.USER_GRPC_ADDRESS = telegram[
            "user_grpc_address"
        ]

        self.TELEGRAM_SERVICE_API_KEY = telegram[
            "service_api_key"
        ]