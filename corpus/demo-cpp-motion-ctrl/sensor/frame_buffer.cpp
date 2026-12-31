#include "sensor/frame_buffer.hpp"

#include <cstdio>
#include <cstring>

namespace sensor {

size_t FrameBuffer::CopyFrameUnsafe(const RawSensorFrame* frame) {
    const size_t n = frame->length;
    std::memcpy(storage_, frame->payload, n);
    used_ = n;
    return used_;
}

size_t FrameBuffer::CopyFrameChecked(const RawSensorFrame* frame) {
    if (frame == nullptr || frame->payload == nullptr || frame->length == 0) {
        return 0;
    }
    if (frame->length > kMaxFrameBytes) {
        return 0;
    }
    std::memcpy(storage_, frame->payload, frame->length);
    used_ = frame->length;
    return used_;
}

void FrameBuffer::DumpFrameForDebug(const RawSensorFrame* frame) const {
#ifdef SANDBOX_DEBUG_DUMP
    if (frame != nullptr) {
        std::printf("seq=%llu len=%zu\n",
                    static_cast<unsigned long long>(frame->sequence),
                    frame->length);
    }
#else
    (void)frame;
#endif
}

} // namespace sensor
