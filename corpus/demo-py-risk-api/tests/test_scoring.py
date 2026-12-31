"""风控评分引擎单元测试。"""

from scoring.engine import evaluate_risk


def test_smoke_evaluate():
    evaluate_risk("alice", 10000, 0)
    assert True


def test_blacklisted_user_rejected():
    result = evaluate_risk("blocked_01", 1000, 0)
    assert result["decision"] == "reject"
    assert result["score"] == 100
