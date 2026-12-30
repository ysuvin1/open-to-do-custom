package app.opentodo.kit

import androidx.compose.animation.core.Animatable
import androidx.compose.foundation.BorderStroke
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.defaultMinSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.shadow
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import app.opentodo.SurfaceChannel
import org.json.JSONObject
import kotlin.math.abs

/** A text button of the kit: PAPER 44dp hit target, 15/700 or 13/700 weight, radius 8dp. */
@Composable
fun KitTextButton(label: String, onClick: () -> Unit, modifier: Modifier = Modifier, role: String = "accent") {
    val kit = Kit.current
    BasicText(
        label,
        modifier
            .defaultMinSize(minHeight = Tokens.Size.HIT_TARGET.dp)
            .clip(RoundedCornerShape(Tokens.Radius.CONTROL.dp))
            .clickable(remember { MutableInteractionSource() }, kit.ripple, role = Role.Button, onClick = onClick)
            .padding(horizontal = 12.dp, vertical = 12.dp),
        style = kit.text(Tokens.Type.META, role).copy(fontWeight = FontWeight.Bold),
    )
}

/**
 * The phone's group header (PAPER): 15/700 title, plain tabular count (no artificial pill badge), and optional action.
 */
@Composable
fun SectionHeader(title: String, modifier: Modifier = Modifier, count: Int? = null, countLabel: String? = null, action: String? = null, onAction: () -> Unit = {}) {
    val kit = Kit.current
    Row(modifier.fillMaxWidth().heightIn(min = 38.dp), verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        Row(Modifier.weight(1f).semantics(mergeDescendants = true) { heading() }, verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(8.dp)) {
            BasicText(title, Modifier.weight(1f, fill = false), style = kit.text(Tokens.Type.H3, "textStrong"), maxLines = 1, overflow = TextOverflow.Ellipsis)
            if (count != null) {
                BasicText(
                    "$count",
                    Modifier.semantics { countLabel?.let { contentDescription = it } },
                    style = kit.text(Tokens.Type.META, "muted").copy(fontFeatureSettings = "tnum"),
                )
            }
        }
        if (action != null) KitTextButton(action, onAction)
    }
}

/** The phone's calm empty state (PAPER): left-aligned title, optional line, and optional action. */
@Composable
fun EmptyState(title: String, modifier: Modifier = Modifier, detail: String? = null, action: String? = null, onAction: () -> Unit = {}) {
    val kit = Kit.current
    Column(modifier.fillMaxWidth().padding(horizontal = Tokens.Space.PAGE_GUTTER.dp, vertical = 24.dp), horizontalAlignment = Alignment.Start, verticalArrangement = Arrangement.spacedBy(8.dp)) {
        BasicText(title, Modifier.semantics { heading() }, style = kit.text(Tokens.Type.BODY, "textStrong").copy(fontWeight = FontWeight.Bold, textAlign = TextAlign.Start))
        if (detail != null) BasicText(detail, Modifier.widthIn(max = 384.dp), style = kit.text(Tokens.Type.META, "muted").copy(textAlign = TextAlign.Start))
        if (action != null) KitTextButton(action, onAction)
    }
}

/** The Undo of a change (native-surfaces D3: undo is the engine's): the `undo` intent with the token the change's answer carried. */
object Undo {
    const val INTENT = "undo"

    fun args(token: String): JSONObject = JSONObject().put("token", token)

    /** Sends the `undo` intent through [channel]; [done] gets the web app's answer. */
    fun send(channel: SurfaceChannel, token: String, done: (SurfaceChannel.Answer) -> Unit = {}) = channel.intent(INTENT, args(token), done)

    /** A horizontal drag past this share of the toast's width dismisses it. */
    const val DISMISS_AT = 0.35f
}

/**
 * The undo message (`UndoToast`): the web app's text with its Undo, on the surface with the
 * control radius and a hairline. It leaves after [durationMs], on a sideways swipe, or when Undo
 * is pressed, calling [onGone] once. Announced politely.
 */
@Composable
fun UndoToast(message: String, undoLabel: String, onUndo: () -> Unit, onGone: () -> Unit, modifier: Modifier = Modifier, durationMs: Long = 5000) {
    val kit = Kit.current
    val offset = remember { Animatable(0f) }
    val scope = rememberCoroutineScope()
    var width = 1f
    LaunchedEffect(message) {
        delay(durationMs)
        onGone()
    }
    Row(
        modifier
            .fillMaxWidth()
            .graphicsLayer {
                translationX = offset.value
                alpha = 1f - (abs(offset.value) / size.width).coerceIn(0f, 1f)
                width = size.width
            }
            .draggable(
                rememberDraggableState { scope.launch { offset.snapTo(offset.value + it) } },
                Orientation.Horizontal,
                onDragStopped = {
                    if (abs(offset.value) > width * Undo.DISMISS_AT) onGone() else offset.animateTo(0f)
                },
            )
            .shadow(4.dp, RoundedCornerShape(Tokens.Radius.CONTROL.dp), ambientColor = kit.color("scrim"), spotColor = kit.color("scrim"))
            .border(BorderStroke(1.dp, kit.color("border")), RoundedCornerShape(Tokens.Radius.CONTROL.dp))
            .background(kit.color("surface"), RoundedCornerShape(Tokens.Radius.CONTROL.dp))
            .padding(start = 12.dp, end = 4.dp)
            .semantics { liveRegion = LiveRegionMode.Polite },
        verticalAlignment = Alignment.CenterVertically,
        horizontalArrangement = Arrangement.spacedBy(12.dp),
    ) {
        BasicText(message, Modifier.weight(1f).padding(vertical = 8.dp), style = kit.text(Tokens.Type.BODY, "text"))
        KitTextButton(undoLabel, {
            onUndo()
            onGone()
        })
    }
}
