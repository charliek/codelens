// Several declarations in one file: the top-level functions compile to the
// ReportsKt facade class, and ReportRow / ReportDefaults are separate classes,
// yet all of them come from Reports.kt.
package com.example.orders.report

import com.example.orders.domain.Money
import com.example.orders.domain.Order
import com.example.orders.domain.OrderStatus

data class ReportRow(
    val orderId: String,
    val customerId: String,
    val total: Money,
    val status: OrderStatus,
)

object ReportDefaults {
    const val CURRENCY = "USD"
    val terminalStatuses: Set<OrderStatus> = OrderStatus.entries.filter { it.isTerminal }.toSet()
}

/** An extension function: a static method on ReportsKt taking the Order receiver. */
fun Order.toRow(): ReportRow = ReportRow(id(), customerId(), total(), status())

fun summarize(orders: List<Order>): Map<OrderStatus, Int> = orders.groupingBy { it.status() }.eachCount()

fun grandTotal(orders: List<Order>): Money = orders.map { it.total() }.reduceOrNull(Money::plus) ?: Money.ZERO_USD
