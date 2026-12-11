package com.example.orders.repo;

import com.example.orders.domain.Order;
import com.example.orders.domain.OrderStatus;
import java.util.List;
import java.util.Optional;

public interface OrderRepository {
    Optional<Order> findById(String id);

    List<Order> findByStatus(OrderStatus status);

    Order save(Order order);
}
