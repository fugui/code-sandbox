#pragma once

namespace motion {

struct MotionSegment {
    double distance_mm;
    int duration_ms;
    double peak_velocity_mm_s;
};

class TrajectoryPlanner {
public:
    double ComputeAverageVelocity(double start_mm, double target_mm, int duration_ms) const;
    int ComputeStepCount(int total_ms, int interval_ms) const;
    MotionSegment BuildSegment(double start_mm, double target_mm, int duration_ms) const;
};

} // namespace motion
