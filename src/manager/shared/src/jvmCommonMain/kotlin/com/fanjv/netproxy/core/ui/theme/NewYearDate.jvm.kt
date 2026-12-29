package com.fanjv.netproxy.core.ui.theme

import java.time.Instant
import java.time.ZoneId

internal actual fun dashboardDay(epochMillis: Long): DashboardDay {
    val zone = ZoneId.systemDefault()
    val date = Instant.ofEpochMilli(epochMillis).atZone(zone).toLocalDate()
    val midnight = date.plusDays(1).atStartOfDay(zone).toInstant().toEpochMilli()
    return DashboardDay(date.year, date.monthValue, date.dayOfMonth, midnight)
}
