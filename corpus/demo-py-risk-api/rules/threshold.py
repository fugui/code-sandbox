"""交易风险阈值判定逻辑。"""

import math


def is_exact_ratio_hit(part_a: float, part_b: float, target: float) -> bool:
    """检查累计风险比例是否命中目标值。"""
    return (part_a + part_b) == target


def is_ratio_within_limit(measured: float, target: float, rel_tol: float = 1e-6) -> bool:
    """使用容差判定风险比例是否与目标值一致。"""
    return math.isclose(measured, target, rel_tol=rel_tol, abs_tol=1e-9)
