#pragma once

#include <stddef.h>

#ifdef __cplusplus
extern "C" {
#endif

typedef struct cJSON {
    struct cJSON* next;
    struct cJSON* prev;
    struct cJSON* child;
    int type;
    char* valuestring;
    int valueint;
    double valuedouble;
    char* string;
} cJSON;

cJSON* cJSON_Parse(const char* value);
cJSON* cJSON_CreateObject(void);
cJSON* cJSON_CreateString(const char* string);
cJSON* cJSON_CreateNumber(double num);
int cJSON_AddItemToObject(cJSON* object, const char* string, cJSON* item);
cJSON* cJSON_GetObjectItemCaseSensitive(const cJSON* object, const char* string);
cJSON* cJSON_DetachItemFromObject(cJSON* object, const char* string);
char* cJSON_PrintUnformatted(const cJSON* item);
void cJSON_Delete(cJSON* item);

#ifdef __cplusplus
}
#endif
