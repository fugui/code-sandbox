#include "config/loader.hpp"

namespace appconfig {

bool ValidateRuntimeConfig(const RuntimeConfig& cfg, std::string& err_msg) {
    if (cfg.listen_addr.empty()) {
        err_msg = "listen_addr is empty";
        return false;
    }
    if (cfg.min_axis_mm >= cfg.max_axis_mm) {
        err_msg = "invalid axis range";
        return false;
    }
    if (cfg.cycle_ms <= 0) {
        err_msg = "cycle_ms must be positive";
        return false;
    }
    if (cfg.max_payload_bytes < 1024) {
        err_msg = "max_payload_bytes too small";
        return false;
    }
    return true;
}

} // namespace appconfig
