package com.example.orders.report

import com.example.orders.audit.Audited
import com.example.orders.domain.Order
import com.example.orders.repo.OrderRepository

sealed class ReportFormat {
    data object Csv : ReportFormat()

    data class Table(
        val width: Int,
    ) : ReportFormat()
}

class ReportService(
    private val repository: OrderRepository,
) {
    @Audited(action = "report")
    fun render(
        orders: List<Order>,
        format: ReportFormat,
    ): String {
        val rows = orders.map { it.toRow() }
        return when (format) {
            ReportFormat.Csv -> rows.joinToString("\n") { "${it.orderId},${it.customerId},${it.total.amount()}" }
            is ReportFormat.Table -> rows.joinToString("\n") { it.orderId.padEnd(format.width) + it.total }
        }
    }

    fun lookup(id: String): ReportRow? = repository.findById(id).map { it.toRow() }.orElse(null)

    companion object {
        fun csv(): ReportFormat = ReportFormat.Csv
    }
}
