package com.example.orders.domain;

/**
 * A sealed hierarchy whose permitted subtypes are nested records, so each is an
 * inner class (PaymentMethod$Card, ...) compiled from this one file.
 */
public sealed interface PaymentMethod permits PaymentMethod.Card, PaymentMethod.BankTransfer, PaymentMethod.Wallet {
    record Card(String network, String last4) implements PaymentMethod {}

    record BankTransfer(String iban) implements PaymentMethod {}

    record Wallet(String provider, String account) implements PaymentMethod {}
}
