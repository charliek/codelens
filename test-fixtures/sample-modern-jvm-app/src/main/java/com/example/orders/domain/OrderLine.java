package com.example.orders.domain;

public record OrderLine(String sku, int quantity, Money unitPrice) {
    public Money subtotal() {
        return unitPrice.times(quantity);
    }
}
