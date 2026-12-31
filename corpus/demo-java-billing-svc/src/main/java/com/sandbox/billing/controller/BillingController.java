package com.sandbox.billing.controller;

import com.sandbox.billing.service.BillingService;

public class BillingController {
    private final BillingService billingService;

    public BillingController(BillingService billingService) {
        this.billingService = billingService;
    }

    public String submitCharge(String orderId, long amountCents) {
        return billingService.recordCharge(orderId, amountCents);
    }
}
