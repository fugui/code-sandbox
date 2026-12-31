package com.sandbox.billing.service;

public class BillingService {
    public String recordCharge(String orderId, long amountCents) {
        if (amountCents <= 0) {
            throw new IllegalArgumentException("amount must be positive");
        }
        return orderId + ":" + amountCents;
    }
}
