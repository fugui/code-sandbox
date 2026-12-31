"""风控特征提取。"""


def build_features(amount_cents: int, recent_failures: int) -> dict:
    return {
        "amount_ratio": amount_cents / 500000.0,
        "failure_penalty": recent_failures * 15,
    }
