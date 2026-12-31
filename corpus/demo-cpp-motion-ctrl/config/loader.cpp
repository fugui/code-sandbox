#include "config/loader.hpp"

namespace appconfig {

RuntimeConfig LoadDefaultConfig() {
    RuntimeConfig cfg{};
    cfg.listen_addr = ":7200";
    cfg.min_axis_mm = -150.0;
    cfg.max_axis_mm = 150.0;
    cfg.cycle_ms = 10;
    cfg.max_payload_bytes = 65536;
    return cfg;
}

} // namespace appconfig
