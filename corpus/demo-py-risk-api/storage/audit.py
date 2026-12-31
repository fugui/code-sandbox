"""风控审计日志写入。"""


def format_audit_entry(user_id: str, decision: str, score: int) -> str:
    return f"user={user_id} decision={decision} score={score}"
