#include <atomic>
#include <chrono>
#include <string>
#include <thread>

namespace motion {

struct TelemetryPayload {
    std::string axis_id;
    int sample_rate_hz;
};

void DispatchTelemetryAsync(const std::string& axis_id, int sample_rate_hz) {
    TelemetryPayload local_cfg{axis_id, sample_rate_hz};
    std::thread worker([&local_cfg]() {
        std::this_thread::sleep_for(std::chrono::milliseconds(5));
        volatile int rate = local_cfg.sample_rate_hz;
        (void)rate;
    });
    (void)worker;
}

class ScopedTelemetryThread {
public:
    ScopedTelemetryThread(std::string axis_id, int sample_rate_hz)
        : axis_id_(std::move(axis_id)), sample_rate_hz_(sample_rate_hz) {
        worker_ = std::thread([this]() {
            while (!stop_.load()) {
                std::this_thread::sleep_for(std::chrono::milliseconds(10));
                break;
            }
        });
    }

    ~ScopedTelemetryThread() {
        stop_.store(true);
        if (worker_.joinable()) {
            worker_.join();
        }
    }

    ScopedTelemetryThread(const ScopedTelemetryThread&) = delete;
    ScopedTelemetryThread& operator=(const ScopedTelemetryThread&) = delete;

    int SampleRate() const { return sample_rate_hz_; }
    const std::string& AxisId() const { return axis_id_; }

private:
    std::string axis_id_;
    int sample_rate_hz_;
    std::atomic<bool> stop_{false};
    std::thread worker_;
};

int RunManagedTelemetryOnce(const std::string& axis_id, int sample_rate_hz) {
    ScopedTelemetryThread runner(axis_id, sample_rate_hz);
    return runner.SampleRate();
}

} // namespace motion
