package com.example.orders.service;

import com.example.orders.audit.Audited;
import com.example.orders.audit.Command;
import com.example.orders.domain.Order;
import com.example.orders.domain.OrderStatus;
import com.example.orders.exception.OrderNotFoundException;
import com.example.orders.repo.OrderRepository;
import java.util.List;
import java.util.concurrent.ExecutionException;
import java.util.concurrent.Executors;
import java.util.concurrent.Future;

public class OrderService {
    /** The caller on whose behalf an operation runs (JEP 506 scoped values, final in Java 25). */
    public static final ScopedValue<String> CALLER = ScopedValue.newInstance();

    private final OrderRepository repository;
    private final PaymentService payments;

    public OrderService(OrderRepository repository, PaymentService payments) {
        this.repository = repository;
        this.payments = payments;
    }

    @Command("pay")
    public Order pay(String orderId) {
        Order order = repository.findById(orderId).orElseThrow(() -> new OrderNotFoundException(orderId));
        String receipt = """
                Paid %s with %s
                Total %s (fee %s)
                """.formatted(order.id(), payments.describe(order.payment()), order.total(), payments.fee(order.payment(), order.total()));
        System.out.print(receipt);
        return repository.save(order.withStatus(OrderStatus.PAID));
    }

    /** Pays every pending order, one virtual thread per order, as a given caller. */
    @Audited(action = "bulk-pay")
    public List<Order> payAllPending(String caller) throws InterruptedException {
        List<Order> pending = repository.findByStatus(OrderStatus.PENDING);
        try (var executor = Executors.newVirtualThreadPerTaskExecutor()) {
            List<Future<Order>> futures = pending.stream()
                    .map(order -> executor.submit(() -> ScopedValue.where(CALLER, caller).call(() -> pay(order.id()))))
                    .toList();
            return futures.stream().map(OrderService::await).toList();
        }
    }

    private static Order await(Future<Order> future) {
        try {
            return future.get();
        } catch (InterruptedException e) {
            Thread.currentThread().interrupt();
            throw new IllegalStateException(e);
        } catch (ExecutionException e) {
            throw new IllegalStateException(e.getCause());
        }
    }
}
