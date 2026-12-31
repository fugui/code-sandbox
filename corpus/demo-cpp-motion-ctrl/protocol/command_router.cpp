#include "motion/axis_controller.hpp"
#include "protocol/dispatch_table.hpp"
#include "protocol/json_codec.hpp"
#include "sensor/laser_calibration.hpp"

#include <string>

namespace protocol {

std::string RouteMoveRequest(const std::string& raw_json,
                             motion::AxisController& controller,
                             const sensor::LaserCalibration& calibration) {
    JsonCodec codec;
    std::string axis;
    if (!codec.ExtractAxisCommand(raw_json, axis)) {
        return codec.BuildAckPayload("unknown", false);
    }
    const bool ready = calibration.IsWithinTolerance(controller.PositionMm(), 0.0);
    const bool moved = ready ? controller.MoveTo(10.0, 200) : controller.MoveTo(5.0, 100);
    return codec.BuildAckPayload(axis, moved);
}

} // namespace protocol
