#pragma once

#include <string>

namespace protocol {

class JsonCodec {
public:
    bool ExtractAxisCommand(const std::string& raw_json, std::string& out_axis) const;
    std::string EncodeAxisStatus(const std::string& axis_id, double position_mm) const;
    bool RemoveAndValidateTag(const std::string& raw_json, std::string& out_tag) const;
    std::string BuildAckPayload(const std::string& axis_id, bool accepted) const;
    bool ParseHeaderChecked(const std::string& raw_json, int& out_code) const;
};

} // namespace protocol
