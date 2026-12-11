package com.example.orders.domain;

import java.util.List;

public record Order(String id, String customerId, List<OrderLine> lines, OrderStatus status, PaymentMethod payment) {
    public Order {
        lines = List.copyOf(lines);
    }

    public Money total() {
        return lines.stream().map(OrderLine::subtotal).reduce(Money::plus).orElse(Money.ZERO_USD);
    }

    /** First and last lines via the Java 21 SequencedCollection API. */
    public OrderLine firstLine() {
        return lines.getFirst();
    }

    public OrderLine lastLine() {
        return lines.getLast();
    }

    public Order withStatus(OrderStatus next) {
        return new Order(id, customerId, lines, next, payment);
    }
}
