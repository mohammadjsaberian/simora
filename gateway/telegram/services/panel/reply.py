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
                KeyboardButton("🛒 E-commerce"),
                KeyboardButton("🛍 Retail"),
            ],
            [
                KeyboardButton("🍽 Food & Beverage"),
                KeyboardButton("👕 Clothing"),
            ],
            [
                KeyboardButton("💰 Finance"),
                KeyboardButton("🛡 Insurance"),
            ],
            [
                KeyboardButton("🎓 Education"),
                KeyboardButton("🏥 Healthcare"),
            ],
            [
                KeyboardButton("🎮 Gaming"),
                KeyboardButton("🎬 Media"),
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