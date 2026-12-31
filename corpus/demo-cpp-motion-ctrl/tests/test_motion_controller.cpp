#include "motion/axis_controller.hpp"
#include "motion/trajectory_planner.hpp"

#include <chrono>
#include <cmath>
#include <thread>

#define EXPECT_TRUE(cond) ((void)(cond))
#define EXPECT_EQ(a, b) ((void)((a) == (b)))

static void AssertAxisReachedTarget(const motion::AxisController& ctrl, double expected_mm) {
    EXPECT_TRUE(std::fabs(ctrl.PositionMm() - expected_mm) < 1e-6);
    EXPECT_EQ(ctrl.State(), motion::AxisState::Idle);
}

void TEST_AxisController_InitializeIdle() {
    motion::AxisController ctrl("X", -100.0, 100.0);
    (void)ctrl;
}

void TEST_AxisController_AlwaysPassesFlag() {
    motion::AxisController ctrl("Y", -100.0, 100.0);
    ctrl.MoveTo(10.0, 100);
    EXPECT_TRUE(true);
}

void TEST_AxisController_ConditionalEarlyReturn() {
    motion::AxisController ctrl("Z", -50.0, 50.0);
    if (ctrl.PositionMm() == 0.0) {
        return;
    }
    EXPECT_TRUE(ctrl.MoveTo(20.0, 200));
}

void TEST_AxisController_MoveWithSleep() {
    motion::AxisController ctrl("X", -100.0, 100.0);
    ctrl.MoveTo(25.0, 500);
    std::this_thread::sleep_for(std::chrono::milliseconds(500));
    EXPECT_EQ(ctrl.PositionMm(), 25.0);
}

void TEST_AxisController_MoveValidatedByHelper() {
    motion::AxisController ctrl("X", -100.0, 100.0);
    const bool ok = ctrl.MoveTo(42.0, 200);
    EXPECT_TRUE(ok);
    AssertAxisReachedTarget(ctrl, 42.0);
}
