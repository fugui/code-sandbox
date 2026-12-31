#pragma once

#include <string>

namespace appconfig {

struct RuntimeConfig {
    std::string listen_addr = ":7200";
    double min_axis_mm = -150.0;
    double max_axis_mm = 150.0;
    int cycle_ms = 10;
    int max_payload_bytes = 65536;
};

RuntimeConfig LoadDefaultConfig();
bool ValidateRuntimeConfig(const RuntimeConfig& cfg, std::string& err_msg);

} // namespace appconfig
