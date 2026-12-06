package com.tracknode.app.core

import org.junit.Assert.assertEquals
import org.junit.Test
import java.time.Instant

class FormattersTest {
    @Test
    fun `formata em UTC com data valida ou devolve o texto`() {
        assertEquals("05/12/2026 · 11:20 UTC", formatUtc("2026-12-05T11:20:00.123456Z"))
        assertEquals("05/12/2026 · 11:20 UTC", formatUtc("2026-12-05T11:20:00Z"))
        assertEquals("ontem", formatUtc("ontem"))
    }

    @Test
    fun `cinco casas decimais e nunca menos zero`() {
        assertEquals("-2.53070", fixed5(-2.5307))
        assertEquals("0.50000", fixed5(0.5))
        assertEquals("44.30684", fixed5(44.30684))
        assertEquals("0.00000", fixed5(-0.000001))
    }

    @Test
    fun `coordenadas com precisao arredondada para cima`() {
        assertEquals("Local GPS: -2.53070, -44.30680 (±13 m)", formatCoordinates(-2.5307, -44.3068, 12.6))
        assertEquals("Local GPS: 1.00000, 2.00000", formatCoordinates(1.0, 2.0, null))
        assertEquals("Local GPS: 1.00000, 2.00000 (±9 m)", formatCoordinates(1.0, 2.0, 9.0))
    }

    @Test
    fun `hash abreviado`() {
        assertEquals("9f3a1c…e07b52", shortHash("9f3a1c0123456789abcdef0123456789abcdef0123456789abcdef0123e07b52"))
        assertEquals("abc", shortHash("abc"))
    }

    @Test
    fun `recordedAt sai em ISO UTC`() {
        assertEquals("2026-12-05T14:32:10Z", nowIso(Instant.parse("2026-12-05T14:32:10Z")))
    }
}
