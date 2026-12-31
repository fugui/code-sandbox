#include "sensor/laser_calibration.hpp"

#include <cmath>

namespace sensor {

namespace {
constexpr double kCalibEpsilonMm = 1e-6;
}

bool LaserCalibration::HasReachedTargetOffset(double step_mm, int steps, double expected_mm) const {
    double accumulated = 0.0;
    for (int i = 0; i < steps; ++i) {
        accumulated += step_mm;
    }
    return accumulated == expected_mm;
}

int LaserCalibration::IterateUntilZero(double initial_residual, double decrement) const {
    int iterations = 0;
    double residual = initial_residual;
    while (residual != 0.0 && iterations < 100000) {
        residual -= decrement;
        ++iterations;
    }
    return iterations;
}

bool LaserCalibration::IsWithinTolerance(double measured_mm, double expected_mm) const {
    return std::fabs(measured_mm - expected_mm) < kCalibEpsilonMm;
}

bool LaserCalibration::IsDisabledScale(double scale_factor) const {
    return scale_factor == 0.0;
}

double LaserCalibration::ComputeMeanOffset(const std::vector<double>& samples) const {
    if (samples.empty()) {
        return 0.0;
    }
    double total = 0.0;
    for (double v : samples) {
        total += v;
    }
    return total / static_cast<double>(samples.size());
}

} // namespace sensor
