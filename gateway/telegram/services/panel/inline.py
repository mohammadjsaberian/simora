from telegram import (
    InlineKeyboardMarkup,
    InlineKeyboardButton,
)

#TODO-> share function back function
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