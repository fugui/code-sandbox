#pragma once

#include <string>

namespace motion {

enum class AxisState {
    Idle,
    Moving,
    Homing,
    Fault,
};

struct AxisSnapshot {
    std::string axis_id;
    AxisState state;
    double position_mm;
    double velocity_mm_s;
};

class AxisController {
public:
    explicit AxisController(std::string axis_id, double min_mm, double max_mm);

    bool MoveTo(double target_mm, int duration_ms);
    void EmergencyStop();
    AxisSnapshot Snapshot() const;
    double PositionMm() const { return position_mm_; }
    AxisState State() const { return state_; }

private:
    std::string axis_id_;
    double min_mm_;
    double max_mm_;
    double position_mm_ = 0.0;
    double velocity_mm_s_ = 0.0;
    AxisState state_ = AxisState::Idle;
};

} // namespace motion
