from enum import Enum

from pydantic import BaseModel, Field, field_validator


class BusinessType(str, Enum):
    ECOMMERCE = "ecommerce"
    RETAIL = "retail"
    FOOD_AND_BEVERAGE = "food_and_beverage"
    HEALTHCARE = "healthcare"
    EDUCATION = "education"

    OTHER = "other"


BUSINESS_TYPE_OPTIONS = (
    (BusinessType.RETAIL, 1, "🛍 Retail"),
    (BusinessType.FOOD_AND_BEVERAGE, 2, "🍽 Food & Beverage"),
    (BusinessType.EDUCATION, 3, "🎓 Education"),
    (BusinessType.HEALTHCARE, 4, "🏥 Healthcare"),
    (BusinessType.OTHER, 5, "📦 Other"),
)


BUSINESS_TYPE_TO_PROTO = {
    business_type: proto_value
    for business_type, proto_value, _
    in BUSINESS_TYPE_OPTIONS
}


BUSINESS_TYPE_LABELS = {
    proto_value: label
    for _, proto_value, label
    in BUSINESS_TYPE_OPTIONS
}


BUSINESS_TYPE_BY_PROTO_VALUE = {
    proto_value: business_type
    for business_type, proto_value, _
    in BUSINESS_TYPE_OPTIONS
}


class TelegramIdentityLookup(BaseModel):
    telegram_user_id: int = Field(gt=0)


class BusinessNameInput(BaseModel):

    tenant_name: str = Field(
        min_length=3,
        max_length=191,
    )

    @field_validator(
        "tenant_name",
        mode="before",
    )
    @classmethod
    def normalize(
        cls,
        value,
    ):

        if not isinstance(value, str):
            return value

        return value.strip()


class TelegramIdentityRegistration(
    TelegramIdentityLookup,
    BusinessNameInput,
):

    business_type: BusinessType