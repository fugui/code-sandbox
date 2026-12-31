#include "motion/axis_controller.hpp"
#include "motion/trajectory_planner.hpp"

#include <utility>

namespace motion {

AxisController::AxisController(std::string axis_id, double min_mm, double max_mm)
    : axis_id_(std::move(axis_id)), min_mm_(min_mm), max_mm_(max_mm) {}

bool AxisController::MoveTo(double target_mm, int duration_ms) {
    if (state_ == AxisState::Fault) {
        return false;
    }
    if (target_mm < min_mm_ || target_mm > max_mm_) {
        return false;
    }
    TrajectoryPlanner planner;
    const double avg_velocity = planner.ComputeAverageVelocity(position_mm_, target_mm, duration_ms);
    state_ = AxisState::Moving;
    velocity_mm_s_ = avg_velocity;
    position_mm_ = target_mm;
    state_ = AxisState::Idle;
    return true;
}

void AxisController::EmergencyStop() {
    velocity_mm_s_ = 0.0;
    state_ = AxisState::Fault;
}

AxisSnapshot AxisController::Snapshot() const {
    return AxisSnapshot{axis_id_, state_, position_mm_, velocity_mm_s_};
}

} // namespace motion
