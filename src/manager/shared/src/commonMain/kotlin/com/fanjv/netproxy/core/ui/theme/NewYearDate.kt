package com.fanjv.netproxy.core.ui.theme

import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.lifecycle.Lifecycle
import androidx.lifecycle.compose.LocalLifecycleOwner
import androidx.lifecycle.repeatOnLifecycle
import kotlinx.coroutines.delay
import kotlin.time.Clock

internal class DashboardDay(year: Int, month: Int, day: Int, val nextMidnight: Long) {
    val newYear = year.takeIf { month == 1 && day == 1 }
}

internal expect fun dashboardDay(epochMillis: Long): DashboardDay

@Composable
internal fun rememberNewYear(): Int? {
    val lifecycle = LocalLifecycleOwner.current.lifecycle
    val initial = remember { dashboardDay(Clock.System.now().toEpochMilliseconds()).newYear }
    val year by produceState(initial, lifecycle) {
        lifecycle.repeatOnLifecycle(Lifecycle.State.STARTED) {
            while (true) {
                val now = Clock.System.now().toEpochMilliseconds()
                val day = dashboardDay(now)
                value = day.newYear
                // 按当地日历等到次日零点，避免固定 24 小时跨过夏令时边界。
                delay(day.nextMidnight - now)
            }
        }
    }
    return year
}
