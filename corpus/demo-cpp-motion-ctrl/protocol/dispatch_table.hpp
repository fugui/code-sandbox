#pragma once

#include <string>
#include <unordered_map>

namespace protocol {

class DispatchTable {
public:
    void Register(const std::string& command, int priority);
    std::string BuildSignatureDigest() const;
    std::string BuildCanonicalDigest() const;
    int SumPriorities() const;

private:
    std::unordered_map<std::string, int> routes_;
};

} // namespace protocol
