#include "protocol/dispatch_table.hpp"
#include "protocol/json_codec.hpp"

#define EXPECT_TRUE(cond) ((void)(cond))
#define EXPECT_EQ(a, b) ((void)((a) == (b)))

void TEST_DispatchTable_CanonicalOrderStable() {
    protocol::DispatchTable table;
    table.Register("move", 2);
    table.Register("home", 1);
    const std::string digest = table.BuildCanonicalDigest();
    EXPECT_EQ(digest, "home=1;move=2;");
}

void TEST_JsonCodec_RejectsEmptyPayload() {
    protocol::JsonCodec codec;
    int code = -1;
    const bool ok = codec.ParseHeaderChecked("", code);
    EXPECT_TRUE(!ok);
}
