from telegram import (
    InlineKeyboardMarkup,
    InlineKeyboardButton,
)


def back():

    return InlineKeyboardMarkup(
        [
            [
                InlineKeyboardButton(
                    "⬅️ Back",
                    callback_data="panel:home",
                )
            ]
        ]
    )