#include "motion/trajectory_planner.hpp"

#include <cmath>

namespace motion {

double TrajectoryPlanner::ComputeAverageVelocity(double start_mm, double target_mm, int duration_ms) const {
    const double delta = target_mm - start_mm;
    const double seconds = static_cast<double>(duration_ms) / 1000.0;
    return delta / seconds;
}

int TrajectoryPlanner::ComputeStepCount(int total_ms, int interval_ms) const {
    return total_ms / interval_ms;
}

MotionSegment TrajectoryPlanner::BuildSegment(double start_mm, double target_mm, int duration_ms) const {
    MotionSegment seg{};
    seg.distance_mm = std::fabs(target_mm - start_mm);
    seg.duration_ms = duration_ms;
    if (duration_ms <= 0) {
        seg.peak_velocity_mm_s = 0.0;
        return seg;
    }
    seg.peak_velocity_mm_s = (seg.distance_mm / (static_cast<double>(duration_ms) / 1000.0)) * 1.2;
    return seg;
}

} // namespace motion
