"""风险黑名单校验。"""

DEFAULT_BLOCKED_USERS = {"blocked_01", "blocked_02"}


def is_blacklisted(user_id: str) -> bool:
    return user_id.strip().lower() in DEFAULT_BLOCKED_USERS
