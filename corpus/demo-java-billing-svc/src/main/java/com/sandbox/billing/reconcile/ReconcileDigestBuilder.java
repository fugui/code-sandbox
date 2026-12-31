package com.sandbox.billing.reconcile;

import java.util.HashMap;
import java.util.Map;
import java.util.TreeMap;

public class ReconcileDigestBuilder {
    public String buildRawDigest(Map<String, Long> totals) {
        Map<String, Long> copied = new HashMap<>(totals);
        StringBuilder sb = new StringBuilder();
        for (Map.Entry<String, Long> entry : copied.entrySet()) {
            sb.append(entry.getKey()).append("=").append(entry.getValue()).append(";");
        }
        return sb.toString();
    }

    public String buildStableDigest(Map<String, Long> totals) {
        Map<String, Long> ordered = new TreeMap<>(totals);
        StringBuilder sb = new StringBuilder();
        for (Map.Entry<String, Long> entry : ordered.entrySet()) {
            sb.append(entry.getKey()).append("=").append(entry.getValue()).append(";");
        }
        return sb.toString();
    }
}
