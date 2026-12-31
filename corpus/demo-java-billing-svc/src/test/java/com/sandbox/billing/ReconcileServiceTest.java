package com.sandbox.billing;

import com.sandbox.billing.reconcile.ReconcileDigestBuilder;

import java.util.Map;

public class ReconcileServiceTest {
    public void verifyStableDigest() {
        ReconcileDigestBuilder builder = new ReconcileDigestBuilder();
        String out = builder.buildStableDigest(Map.of("wechat", 200L, "alipay", 100L));
        if (!"alipay=100;wechat=200;".equals(out)) {
            throw new AssertionError("unexpected digest: " + out);
        }
    }
}
