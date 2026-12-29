@file:OptIn(kotlin.js.ExperimentalWasmJsInterop::class)

package com.fanjv.netproxy.core.ui.theme

@JsName("Date")
private external class BrowserDate(timestamp: Double) : JsAny {
    fun getFullYear(): Int
    fun getMonth(): Int
    fun getDate(): Int
    fun setHours(hours: Int, minutes: Int, seconds: Int, millis: Int): Double
}

internal actual fun dashboardDay(epochMillis: Long): DashboardDay {
    val date = BrowserDate(epochMillis.toDouble())
    return DashboardDay(date.getFullYear(), date.getMonth() + 1, date.getDate(), date.setHours(24, 0, 0, 0).toLong())
}
