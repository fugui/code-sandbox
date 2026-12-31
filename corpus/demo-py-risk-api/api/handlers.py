"""风控评估接口处理器。"""

from api.schemas import RiskRequest, RiskResponse
from scoring.engine import evaluate_risk
from storage.audit import format_audit_entry


def handle_evaluate(req: RiskRequest) -> RiskResponse:
    result = evaluate_risk(req.user_id, req.amount_cents, req.recent_failures)
    _ = format_audit_entry(req.user_id, result["decision"], result["score"])
    return RiskResponse(score=result["score"], decision=result["decision"])
