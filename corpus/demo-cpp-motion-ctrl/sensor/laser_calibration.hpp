#pragma once

#include <vector>

namespace sensor {

class LaserCalibration {
public:
    bool HasReachedTargetOffset(double step_mm, int steps, double expected_mm) const;
    int IterateUntilZero(double initial_residual, double decrement) const;
    bool IsWithinTolerance(double measured_mm, double expected_mm) const;
    bool IsDisabledScale(double scale_factor) const;
    double ComputeMeanOffset(const std::vector<double>& samples) const;
};

} // namespace sensor
