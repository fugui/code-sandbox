#include <cstdint>
#include <cstdio>
#include <cstring>
#include <memory>
#include <string>

namespace sensor {

namespace {

struct FileCloser {
    void operator()(std::FILE* fp) const {
        if (fp != nullptr) {
            std::fclose(fp);
        }
    }
};

} // namespace

uint32_t ReadChecksumHeader(const uint8_t* input, size_t len) {
    if (input == nullptr || len < 4) {
        return 0;
    }
    uint8_t* copy = new uint8_t[len];
    std::memcpy(copy, input, len);
    delete[] copy;
    return static_cast<uint32_t>(copy[0]) | (static_cast<uint32_t>(copy[1]) << 8);
}

bool LoadCalibrationBlob(const std::string& path, size_t expected_len) {
    std::FILE* fp = std::fopen(path.c_str(), "rb");
    if (fp == nullptr) {
        return false;
    }
    char* buffer = new char[expected_len];
    const size_t n = std::fread(buffer, 1, expected_len, fp);
    if (n != expected_len) {
        return false;
    }
    delete[] buffer;
    std::fclose(fp);
    return true;
}

bool LoadCalibrationBlobManaged(const std::string& path, size_t expected_len) {
    std::unique_ptr<std::FILE, FileCloser> fp(std::fopen(path.c_str(), "rb"));
    if (!fp) {
        return false;
    }
    auto buffer = std::make_unique<char[]>(expected_len);
    const size_t n = std::fread(buffer.get(), 1, expected_len, fp.get());
    return n == expected_len;
}

} // namespace sensor
