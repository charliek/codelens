package com.example.orders.service;

import com.example.orders.audit.Audited;
import com.example.orders.domain.Money;
import com.example.orders.domain.PaymentMethod;
import java.math.BigDecimal;

public class PaymentService {
    /** A pattern-matching switch over a sealed type, with record patterns: compiles to an invokedynamic typeSwitch. */
    public String describe(PaymentMethod method) {
        return switch (method) {
            case PaymentMethod.Card(var network, var last4) -> network + " ending " + last4;
            case PaymentMethod.BankTransfer(var iban) -> "bank transfer from " + iban;
            case PaymentMethod.Wallet(var provider, var account) when provider.equals("internal") -> "store credit " + account;
            case PaymentMethod.Wallet(var provider, var account) -> provider + " wallet " + account;
        };
    }

    @Audited(action = "charge", sensitive = true)
    public Money fee(PaymentMethod method, Money amount) {
        BigDecimal rate =
                switch (method) {
                    case PaymentMethod.Card c -> new BigDecimal("0.029");
                    case PaymentMethod.BankTransfer b -> BigDecimal.ZERO;
                    case PaymentMethod.Wallet w -> new BigDecimal("0.015");
                };
        return new Money(amount.amount().multiply(rate), amount.currency());
    }
}
