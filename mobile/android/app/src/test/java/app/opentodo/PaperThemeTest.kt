package app.opentodo

import app.opentodo.kit.Check
import app.opentodo.kit.FallbackRoles
import app.opentodo.kit.Tokens
import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

/** Verifies PAPER light/dark palette, typography, radii, motion, and checkbox tokens in the Android native kit. */
class PaperThemeTest {
    @Test
    fun lightPaletteMatchesPaperSpec() {
        assertEquals(0xFFFFFFFFL, FallbackRoles.LIGHT["canvas"])
        assertEquals(0xFFFFFFFEL, FallbackRoles.LIGHT["surface"])
        assertEquals(0xFFF9FAFBL, FallbackRoles.LIGHT["sunken"])
        assertEquals(0xFFE5E7EBL, FallbackRoles.LIGHT["border"])
        assertEquals(0xFF111827L, FallbackRoles.LIGHT["text"])
        assertEquals(0xFF4B5563L, FallbackRoles.LIGHT["muted"])
        assertEquals(0xFF111828L, FallbackRoles.LIGHT["accent"])
        assertEquals(0xFFFFFFFFL, FallbackRoles.LIGHT["onAccent"])
        assertEquals(0xFF2563EBL, FallbackRoles.LIGHT["focus"])
        assertEquals(0xFF15803DL, FallbackRoles.LIGHT["success"])
        assertEquals(0xFFB45309L, FallbackRoles.LIGHT["warning"])
        assertEquals(0xFFDC2626L, FallbackRoles.LIGHT["danger"])
        assertEquals(0x66000000L, FallbackRoles.LIGHT["scrim"])
    }

    @Test
    fun darkPaletteMatchesPaperSpec() {
        assertEquals(0xFF1B1D24L, FallbackRoles.DARK["canvas"])
        assertEquals(0xFF2D2F38L, FallbackRoles.DARK["surface"])
        assertEquals(0xFF3D4250L, FallbackRoles.DARK["border"])
        assertEquals(0xFFF1EFE8L, FallbackRoles.DARK["text"])
        assertEquals(0xFFB7BAC4L, FallbackRoles.DARK["muted"])
        assertEquals(0xFFF4D67AL, FallbackRoles.DARK["accent"])
        assertEquals(0xFF1B1D24L, FallbackRoles.DARK["onAccent"])
        assertEquals(0xFF8DB8FFL, FallbackRoles.DARK["focus"])
        assertEquals(0xFF7BCF95L, FallbackRoles.DARK["success"])
        assertEquals(0xFFF0AE55L, FallbackRoles.DARK["warning"])
        assertEquals(0xFFFF8A80L, FallbackRoles.DARK["danger"])
        assertEquals(0x66000000L, FallbackRoles.DARK["scrim"])
    }

    @Test
    fun typographyRadiiMotionAndCheckboxMatchPaperSpec() {
        assertEquals(26f, Tokens.Type.DISPLAY.size, 0f)
        assertEquals(34f, Tokens.Type.DISPLAY.lineHeight, 0f)
        assertEquals(700, Tokens.Type.DISPLAY.weight)
        assertEquals(-0.04f, Tokens.Type.DISPLAY.tracking, 0.0001f)
        assertEquals(15f, Tokens.Type.BODY.size, 0f)
        assertEquals(13f, Tokens.Type.META.size, 0f)
        assertEquals(12f, Tokens.Type.HINT.size, 0f)
        assertTrue(Tokens.Radius.CARD < 20f)
        assertTrue(Tokens.Radius.CONTROL < 20f)
        assertTrue(Tokens.Radius.CHIP < 20f)
        assertEquals(150, Tokens.Duration.UI)
        assertEquals(18f, Check.CIRCLE, 0f)
        assertEquals(4f, Check.CORNER_RADIUS, 0f)
        assertEquals(1.5f, Check.RING_WIDTH, 0f)
        assertEquals(44f, Check.TARGET_WIDTH, 0f)
        assertEquals("accent", Check.FILL)
        assertEquals("onAccent", Check.MARK)
    }
}
