package com.fanjv.netproxy.core.ui.theme

import java.time.LocalDate
import java.time.ZoneId
import kotlin.test.Test
import kotlin.test.assertEquals
import kotlin.test.assertNull

class NewYearDateTest {
    @Test
    fun visibleOnlyOnLocalJanuaryFirst() {
        val zone = ZoneId.systemDefault()
        for (year in 2027..2029) {
            val date = LocalDate.of(year, 1, 1)
            val start = date.atStartOfDay(zone).toInstant().toEpochMilli()
            val end = date.plusDays(1).atStartOfDay(zone).toInstant().toEpochMilli()
            assertNull(dashboardDay(start - 1).newYear)
            assertEquals(start, dashboardDay(start - 1).nextMidnight)
            assertEquals(year, dashboardDay(start).newYear)
            assertEquals(end, dashboardDay(start).nextMidnight)
            assertEquals(year, dashboardDay(end - 1).newYear)
            assertNull(dashboardDay(end).newYear)
            assertNull(dashboardDay(date.plusMonths(1).atStartOfDay(zone).toInstant().toEpochMilli()).newYear)
        }
    }
}
