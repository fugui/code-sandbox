#pragma once

#include <cstddef>
#include <cstdint>

namespace sensor {

struct RawSensorFrame {
    uint64_t sequence;
    const uint8_t* payload;
    size_t length;
};

class FrameBuffer {
public:
    static constexpr size_t kMaxFrameBytes = 256;

    size_t CopyFrameUnsafe(const RawSensorFrame* frame);
    size_t CopyFrameChecked(const RawSensorFrame* frame);
    void DumpFrameForDebug(const RawSensorFrame* frame) const;

private:
    uint8_t storage_[kMaxFrameBytes]{};
    size_t used_ = 0;
};

} // namespace sensor
