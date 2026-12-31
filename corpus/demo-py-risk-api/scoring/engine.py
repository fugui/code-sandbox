"""风控评分主引擎。"""

from rules.blacklist import is_blacklisted
from rules.threshold import is_ratio_within_limit
from scoring.features import build_features


def evaluate_risk(user_id: str, amount_cents: int, recent_failures: int) -> dict:
    if is_blacklisted(user_id):
        return {"score": 100, "decision": "reject"}
    feats = build_features(amount_cents, recent_failures)
    score = min(100, int(feats["amount_ratio"] * 60) + feats["failure_penalty"])
    borderline = is_ratio_within_limit(feats["amount_ratio"], 0.3)
    decision = "review" if (score >= 60 or borderline) else "allow"
    return {"score": score, "decision": decision}
