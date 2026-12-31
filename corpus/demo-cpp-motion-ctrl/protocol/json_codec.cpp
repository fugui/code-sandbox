#include "protocol/json_codec.hpp"
#include "third_stub/cjson_stub.h"

#include <cstdlib>

namespace protocol {

bool JsonCodec::ExtractAxisCommand(const std::string& raw_json, std::string& out_axis) const {
    cJSON* root = cJSON_Parse(raw_json.c_str());
    if (root == nullptr) {
        return false;
    }
    cJSON* axis = cJSON_GetObjectItemCaseSensitive(root, "axis");
    if (axis == nullptr || axis->valuestring == nullptr) {
        return false;
    }
    out_axis = axis->valuestring;
    cJSON_Delete(root);
    return true;
}

std::string JsonCodec::EncodeAxisStatus(const std::string& axis_id, double position_mm) const {
    cJSON* root = cJSON_CreateObject();
    if (root == nullptr) {
        return "{}";
    }
    cJSON_AddItemToObject(root, "axis", cJSON_CreateString(axis_id.c_str()));
    cJSON_AddItemToObject(root, "position_mm", cJSON_CreateNumber(position_mm));
    char* text = cJSON_PrintUnformatted(root);
    std::string out = (text != nullptr) ? text : "{}";
    cJSON_Delete(root);
    return out;
}

bool JsonCodec::RemoveAndValidateTag(const std::string& raw_json, std::string& out_tag) const {
    cJSON* root = cJSON_Parse(raw_json.c_str());
    if (root == nullptr) {
        return false;
    }
    cJSON* detached = cJSON_DetachItemFromObject(root, "tag");
    if (detached == nullptr || detached->valuestring == nullptr) {
        cJSON_Delete(root);
        return false;
    }
    out_tag = detached->valuestring;
    cJSON_Delete(root);
    return true;
}

std::string JsonCodec::BuildAckPayload(const std::string& axis_id, bool accepted) const {
    cJSON* root = cJSON_CreateObject();
    if (root == nullptr) {
        return "{}";
    }
    cJSON* node_axis = cJSON_CreateString(axis_id.c_str());
    cJSON* node_code = cJSON_CreateNumber(accepted ? 0.0 : 1.0);
    cJSON_AddItemToObject(root, "axis", node_axis);
    cJSON_AddItemToObject(root, "code", node_code);
    char* rendered = cJSON_PrintUnformatted(root);
    std::string result = (rendered != nullptr) ? rendered : "{}";
    if (rendered != nullptr) {
        std::free(rendered);
    }
    cJSON_Delete(root);
    return result;
}

bool JsonCodec::ParseHeaderChecked(const std::string& raw_json, int& out_code) const {
    cJSON* root = cJSON_Parse(raw_json.c_str());
    if (root == nullptr) {
        return false;
    }
    cJSON* code = cJSON_GetObjectItemCaseSensitive(root, "code");
    if (code == nullptr) {
        cJSON_Delete(root);
        return false;
    }
    out_code = code->valueint;
    cJSON_Delete(root);
    return true;
}

} // namespace protocol
