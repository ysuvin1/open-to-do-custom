package app.opentodo.surfaces.list

import androidx.compose.foundation.Canvas
import app.opentodo.R
import androidx.compose.ui.platform.testTag
import androidx.compose.ui.graphics.ColorFilter
import androidx.compose.ui.res.painterResource
import androidx.compose.foundation.Image
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxHeight
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.RectangleShape
import androidx.compose.ui.graphics.Shape
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.clearAndSetSemantics
import androidx.compose.ui.semantics.collapse
import androidx.compose.ui.semantics.expand
import androidx.compose.ui.semantics.onClick
import androidx.compose.ui.semantics.role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.opentodo.contract.ShellListSection
import app.opentodo.contract.ShellListTile
import app.opentodo.kit.Kit
import app.opentodo.kit.GlyphIcon
import app.opentodo.kit.Glyph
import app.opentodo.kit.KitTextButton
import app.opentodo.kit.Tokens

/*
 * The parts of the native Today that look like the phone's web Today (native-today-android 3.2,
 * the side-by-side check): the glance as a bento of cards (TodayGlance), each group's rows on one
 * rounded card under a heading with its fold chevron, and Earlier's Reschedule menu. Every word
 * comes from the view; only the drawing is here.
 */

/** PAPER single smooth sheet: rows sit directly on the canvas with 1dp dividers. */
@Composable
internal fun cardColor(): Color = Kit.current.color("canvas")

internal val CARD_SHAPE = RoundedCornerShape(Tokens.Radius.CHIP.dp)

/** Above this font scale the glance's cards stack, each the width of the page (2.5). */
private const val STACK_SCALE = 1.3f

/**
 * Today at a glance (PAPER): one understated tinted core block when Up next exists
 * (#E5E7EB99 light / #3D425099 dark, radius 6dp, padding 13dp/14dp, no border, no gradients/shadows),
 * followed by a flat summary strip for Done today / Late.
 */
@Composable
internal fun Glance(tiles: List<ShellListTile>, modifier: Modifier, onTap: (ShellListTile) -> Unit) {
    val stacked = LocalDensity.current.fontScale > STACK_SCALE
    val next = tiles.firstOrNull { it.kind == "next" }
    val rest = tiles.filter { it.kind != "next" }
    Column(modifier.fillMaxWidth().padding(bottom = 8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        next?.let { NextCard(it, stacked) { onTap(it) } }
        if (stacked || rest.size < 2) rest.forEach { t -> SmallCard(t, Modifier.fillMaxWidth()) { onTap(t) } }
        else Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
            rest.forEach { t -> SmallCard(t, Modifier.weight(1f)) { onTap(t) } }
        }
    }
}

@Composable
private fun Modifier.glanceCard(t: ShellListTile, tappable: Boolean, fill: Color, onTap: () -> Unit): Modifier {
    val kit = Kit.current
    return this
        .clip(CARD_SHAPE)
        .background(fill)
        .let { if (tappable) it.clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onTap) else it }
        .semantics(mergeDescendants = true) { contentDescription = t.a11y }
        .padding(horizontal = 14.dp, vertical = 13.dp)
}

/** A card's name above its figure. */
@Composable
private fun Kicker(text: String, color: String) {
    val kit = Kit.current
    BasicText(
        text,
        style = kit.text(Tokens.Type.META, color).copy(fontWeight = FontWeight.Bold),
        maxLines = 2, overflow = TextOverflow.Ellipsis,
    )
}

@Composable
private fun NextCard(t: ShellListTile, stacked: Boolean, onTap: () -> Unit) {
    val kit = Kit.current
    // PAPER core background: line color at 60% alpha (#E5E7EB99 light / #3D425099 dark), no border.
    val coreFill = kit.color("border").copy(alpha = 0.6f)
    Column(
        Modifier.fillMaxWidth().glanceCard(t, t.route != null, coreFill, onTap),
        verticalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        Row(Modifier.fillMaxWidth(), horizontalArrangement = Arrangement.SpaceBetween, verticalAlignment = Alignment.CenterVertically) {
            Kicker(t.label, "muted")
            t.note?.let { BasicText(it, style = kit.text(Tokens.Type.META, "muted"), maxLines = 1) }
        }
        if (t.value.isNotEmpty()) {
            BasicText(
                t.value,
                style = kit.text(Tokens.Type.DISPLAY, "textStrong").copy(
                    fontSize = 30.sp,
                    lineHeight = 38.sp,
                    fontWeight = FontWeight.Bold,
                    letterSpacing = (-0.045f).let { androidx.compose.ui.unit.TextUnit(it, androidx.compose.ui.unit.TextUnitType.Em) },
                    fontFeatureSettings = "tnum",
                ),
                maxLines = 1,
            )
        }
        BasicText(t.detail ?: "", style = kit.text(Tokens.Type.BODY, "textStrong").copy(fontWeight = FontWeight.Bold), maxLines = if (stacked) 4 else 2, overflow = TextOverflow.Ellipsis)
    }
}

@Composable
private fun SmallCard(t: ShellListTile, modifier: Modifier, onTap: () -> Unit) {
    val kit = Kit.current
    val late = t.kind == "late"
    val tappable = t.route != null || t.section != null
    Column(modifier.glanceCard(t, tappable, kit.color("canvas"), onTap), verticalArrangement = Arrangement.spacedBy(6.dp)) {
        Kicker(t.label, if (late) "danger" else "muted")
        Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            if (late) {
                BasicText(t.value, style = kit.text(Tokens.Type.H2, "danger").copy(fontFeatureSettings = "tnum"), maxLines = 1)
            } else {
                val done = t.done ?: 0L
                val total = t.total ?: 0L
                Ring(done, total, Modifier.size(24.dp))
                val figure = if (t.total != null) "$done" else t.value
                Row(verticalAlignment = Alignment.Bottom) {
                    BasicText(figure, style = kit.text(Tokens.Type.H2, "textStrong").copy(fontFeatureSettings = "tnum"), maxLines = 1)
                    if (t.total != null) BasicText("/$total", Modifier.padding(bottom = 1.dp), style = kit.text(Tokens.Type.BODY, "muted").copy(fontFeatureSettings = "tnum"), maxLines = 1)
                }
            }
            if (!late && t.note != null) {
                Box(Modifier.weight(1f), contentAlignment = Alignment.CenterEnd) {
                    BasicText(t.note!!, style = kit.text(Tokens.Type.META, "muted").copy(fontFeatureSettings = "tnum"), maxLines = 1)
                }
            }
        }
    }
}

/** The day's progress (Ring): flat monochrome track and accent arc (no gradients). */
@Composable
private fun Ring(done: Long, total: Long, modifier: Modifier) {
    val kit = Kit.current
    val track = kit.color("border")
    val arc = kit.color("accent")
    val share = if (total > 0) (done.toFloat() / total).coerceIn(0f, 1f) else 0f
    Canvas(modifier) {
        val w = size.minDimension * 3.5f / 36f
        val inset = w / 2 + size.minDimension * 1.5f / 36f
        val box = androidx.compose.ui.geometry.Size(size.width - inset * 2, size.height - inset * 2)
        drawArc(track, 0f, 360f, false, Offset(inset, inset), box, style = Stroke(w))
        if (share > 0f) drawArc(arc, -90f, 360f * share, false, Offset(inset, inset), box, style = Stroke(w, cap = StrokeCap.Round))
    }
}

/** The `circle-alert` mark: a stroke and a dot. */
@Composable
private fun AlertMark(color: Color, modifier: Modifier) {
    Canvas(modifier) {
        val s = size.minDimension
        val w = s * 0.12f
        drawCircle(color, s / 2 - w / 2, style = Stroke(w))
        drawLine(color, Offset(s / 2, s * 0.3f), Offset(s / 2, s * 0.55f), w, StrokeCap.Round)
        drawCircle(color, w * 0.6f, Offset(s / 2, s * 0.72f))
    }
}

/** PAPER disclosure triangle (M3 5.5H15L9 13.5Z in 18x18 coordinates), rotated -90deg when closed. */
@Composable
internal fun PaperTriangleIcon(color: Color, open: Boolean, modifier: Modifier = Modifier) {
    Canvas(modifier.rotate(if (open) 0f else -90f)) {
        val s = size.minDimension
        val p = Path().apply {
            moveTo(s * (3f / 18f), s * (5.5f / 18f))
            lineTo(s * (15f / 18f), s * (5.5f / 18f))
            lineTo(s * (9f / 18f), s * (13.5f / 18f))
            close()
        }
        drawPath(p, color)
    }
}

/** A chevron pointing right (`chevron-right`); turned for down. */
@Composable
internal fun Chevron(color: Color, modifier: Modifier) {
    Canvas(modifier) {
        val s = size.minDimension
        val p = Path().apply {
            moveTo(s * 0.38f, s * 0.22f)
            lineTo(s * 0.66f, s * 0.5f)
            lineTo(s * 0.38f, s * 0.78f)
        }
        drawPath(p, color, style = Stroke(s * 0.12f, cap = StrokeCap.Round, join = StrokeJoin.Round))
    }
}

/** The header's Search on a phone's tab screen (app-shell "Phone navigation", #3793): the web app opens its search, as the rail's Search does. */
@Composable
internal fun SearchButton(label: String, onClick: () -> Unit) {
    val kit = Kit.current
    Box(
        Modifier.size(Tokens.Size.HIT_TARGET.dp).clip(RoundedCornerShape(Tokens.Radius.CONTROL.dp))
            .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onClick)
            .testTag("list-header-search")
            .semantics { contentDescription = label },
        contentAlignment = Alignment.Center,
    ) {
        Image(painterResource(R.drawable.ic_frame_search), null, Modifier.size(20.dp), colorFilter = ColorFilter.tint(kit.color("muted")))
    }
}

/** The ☰ of the web header (`menu`): three lines. */
@Composable
internal fun DrawerButton(label: String, onClick: () -> Unit) {
    val kit = Kit.current
    val color = kit.color("muted")
    Box(
        Modifier.size(Tokens.Size.HIT_TARGET.dp).clip(RoundedCornerShape(Tokens.Radius.CONTROL.dp))
            .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onClick)
            .semantics { contentDescription = label },
        contentAlignment = Alignment.Center,
    ) {
        Canvas(Modifier.size(18.dp)) {
            val w = size.width
            val stroke = 1.6.dp.toPx()
            for (y in listOf(0.25f, 0.5f, 0.75f)) drawLine(color, Offset(w * 0.12f, size.height * y), Offset(w * 0.88f, size.height * y), stroke, StrokeCap.Round)
        }
    }
}

/**
 * A group's heading (ListGroups on the phone): the fold chevron, the name and its count; its
 * actions on the right, several of them as one button that opens them (Earlier's "Reschedule ▾").
 */
@Composable
internal fun GroupHeading(section: ShellListSection, open: Boolean, modifier: Modifier, onToggle: () -> Unit, onAction: () -> Unit, onMenu: () -> Unit, onAdd: (() -> Unit)? = null, onSectionMenu: (() -> Unit)? = null) {
    val kit = Kit.current
    val actions = section.actions.orEmpty()
    Row(
        modifier.fillMaxWidth().padding(top = 16.dp, bottom = 6.dp).heightIn(min = 36.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        Row(
            Modifier.weight(1f).heightIn(min = Tokens.Size.HIT_TARGET.dp)
                .clickable(remember { MutableInteractionSource() }, indication = null, onClick = onToggle)
                // Read as the web heading is (3.2): its title and count in words, a button that folds, its state.
                .clearAndSetSemantics {
                    heading()
                    contentDescription = section.a11y ?: section.title ?: ""
                    role = Role.Button
                    onClick { onToggle(); true }
                    if (open) collapse { onToggle(); true } else expand { onToggle(); true }
                },
            verticalAlignment = Alignment.CenterVertically,
            horizontalArrangement = Arrangement.spacedBy(8.dp),
        ) {
            PaperTriangleIcon(kit.color("textStrong"), open, Modifier.size(14.dp))
            BasicText(section.title ?: "", Modifier.weight(1f, fill = false), style = kit.text(Tokens.Type.H3, "textStrong"), maxLines = 1, overflow = TextOverflow.Ellipsis)
            section.count?.let { n ->
                BasicText("$n", style = kit.text(Tokens.Type.META, "muted").copy(fontFeatureSettings = "tnum"))
            }
        }
        if (open && actions.isNotEmpty()) {
            val label = section.actionsLabel
            if (label != null && actions.size > 1) MenuPill(label, onMenu)
            else KitTextButton(actions.first().label, onAction)
        }
        // A section's add (SectionHeader's plus): the quick-add sheet for this section (native-lists-polish D4).
        if (onAdd != null) Box(
            Modifier.size(Tokens.Size.HIT_TARGET.dp).clip(CircleShape)
                .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onAdd)
                .semantics { contentDescription = section.add ?: "" },
            contentAlignment = Alignment.Center,
        ) { GlyphIcon(Glyph.PLUS, kit.color("muted"), Modifier.size(18.dp)) }
        // The section's own menu, the web heading's over the list (native-list-menus D2).
        val menu = section.menu
        if (onSectionMenu != null && menu != null) Box(
            Modifier.size(Tokens.Size.HIT_TARGET.dp).clip(CircleShape)
                .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onSectionMenu)
                .semantics { contentDescription = menu.label },
            contentAlignment = Alignment.Center,
        ) { GlyphIcon(Glyph.MORE, kit.color("muted"), Modifier.size(18.dp)) }
    }
}

/** "Reschedule ▾": flat badge-radius button in the danger tone. */
@Composable
private fun MenuPill(label: String, onClick: () -> Unit) {
    val kit = Kit.current
    Row(
        Modifier.heightIn(min = 32.dp).clip(RoundedCornerShape(Tokens.Radius.CHIP.dp)).background(kit.color("dangerSoft"))
            .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onClick)
            .padding(horizontal = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(4.dp),
    ) {
        BasicText(label, style = kit.text(Tokens.Type.META, "danger").copy(fontWeight = FontWeight.Bold), maxLines = 1)
        PaperTriangleIcon(kit.color("danger"), open = true, Modifier.size(10.dp))
    }
}

/** PAPER single smooth sheet: rows are flat rectangles separated by 1dp hairlines, not nested rounded cards. */
internal fun rowShape(first: Boolean, last: Boolean): Shape = RectangleShape
