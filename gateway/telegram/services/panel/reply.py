from telegram import (
    ReplyKeyboardMarkup,
    KeyboardButton,
)


def main_panel():

    return ReplyKeyboardMarkup(
        [
            [
                KeyboardButton("🏢 Business"),
                KeyboardButton("📦 Products"),
            ],
            [
                KeyboardButton("💰 Costs"),
                KeyboardButton("🧪 Simulation"),
            ],
            [
                KeyboardButton("💬 Support"),
                KeyboardButton("📰 News"),
            ],
        ],
        resize_keyboard=True,
    )


def business_type_panel():

    return ReplyKeyboardMarkup(
        [
            [
                KeyboardButton("🛍 Retail"),
                KeyboardButton("🍽 Food & Beverage"),
            ],
            [
                KeyboardButton("🎓 Education"),
                KeyboardButton("🏥 Healthcare"),
            ],
            [
                KeyboardButton("📦 Other"),
            ],
            [
                KeyboardButton("/start"),
                KeyboardButton("/cancel"),
            ],
        ],
        resize_keyboard=True,
    )