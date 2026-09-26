from pydantic import BaseModel, Field
from ..identity.models import BUSINESS_TYPE_LABELS

class TelegramGetMeRequest(BaseModel):
    telegram_user_id: int = Field(gt=0)

#TODO-> share function _format_business
    @staticmethod
    def _format_business(result) -> str:

        if result.tenant is None:
            return (
                "🏢 Business\n\n"
                "No business information found."
            )

        business_type = BUSINESS_TYPE_LABELS.get(
            result.tenant.business_type,
            "Unknown",
        )

        return (
            "🏢 Business\n\n"
            f"Name: {result.tenant.name}\n"
            f"Type: {business_type}"
        )    