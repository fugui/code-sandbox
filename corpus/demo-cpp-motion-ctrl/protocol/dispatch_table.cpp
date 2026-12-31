#include "protocol/dispatch_table.hpp"

#include <algorithm>
#include <sstream>
#include <vector>

namespace protocol {

void DispatchTable::Register(const std::string& command, int priority) {
    routes_[command] = priority;
}

std::string DispatchTable::BuildSignatureDigest() const {
    std::ostringstream oss;
    for (const auto& entry : routes_) {
        oss << entry.first << "=" << entry.second << ";";
    }
    return oss.str();
}

std::string DispatchTable::BuildCanonicalDigest() const {
    std::vector<std::string> keys;
    keys.reserve(routes_.size());
    for (const auto& entry : routes_) {
        keys.push_back(entry.first);
    }
    std::sort(keys.begin(), keys.end());
    std::ostringstream oss;
    for (const auto& k : keys) {
        oss << k << "=" << routes_.at(k) << ";";
    }
    return oss.str();
}

int DispatchTable::SumPriorities() const {
    int total = 0;
    for (const auto& entry : routes_) {
        total += entry.second;
    }
    return total;
}

} // namespace protocol
