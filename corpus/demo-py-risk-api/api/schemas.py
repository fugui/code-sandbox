"""风控 HTTP 请求响应结构。"""

from dataclasses import dataclass


@dataclass
class RiskRequest:
    user_id: str
    amount_cents: int
    recent_failures: int = 0


@dataclass
class RiskResponse:
    score: int
    decision: str
