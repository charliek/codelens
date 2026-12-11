package com.example.orders.exception;

/** Extends a JDK class, so its hierarchy runs through classes codelens reads but never scans. */
public class OrderNotFoundException extends RuntimeException {
    private final String orderId;

    public OrderNotFoundException(String orderId) {
        // Flexible constructor bodies (JEP 513, Java 25): validate before super().
        if (orderId == null || orderId.isBlank()) {
            throw new IllegalArgumentException("orderId required");
        }
        super("order not found: " + orderId);
        this.orderId = orderId;
    }

    public String orderId() {
        return orderId;
    }
}
