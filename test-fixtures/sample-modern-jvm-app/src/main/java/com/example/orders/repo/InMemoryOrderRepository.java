package com.example.orders.repo;

// A Java 25 module import declaration (JEP 511): imports every package that
// java.base exports (java.util, java.util.concurrent, ...) in one line.
import module java.base;

import com.example.orders.domain.Order;
import com.example.orders.domain.OrderStatus;

public final class InMemoryOrderRepository implements OrderRepository {
    private final Map<String, Order> orders = new ConcurrentHashMap<>();

    @Override
    public Optional<Order> findById(String id) {
        return Optional.ofNullable(orders.get(id));
    }

    @Override
    public List<Order> findByStatus(OrderStatus status) {
        return orders.values().stream().filter(o -> o.status() == status).sorted(Comparator.comparing(Order::id)).toList();
    }

    @Override
    public Order save(Order order) {
        orders.put(order.id(), order);
        return order;
    }
}
