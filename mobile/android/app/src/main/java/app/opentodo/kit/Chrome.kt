package app.opentodo.kit

import android.os.Build
import android.os.SystemClock
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.CubicBezierEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.infiniteRepeatable
import androidx.compose.animation.core.rememberInfiniteTransition
import androidx.compose.animation.core.tween
import androidx.compose.animation.core.animateFloat
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.gestures.Orientation
import androidx.compose.foundation.gestures.draggable
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.rememberDraggableState
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxScope
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.imePadding
import androidx.compose.foundation.layout.navigationBarsPadding
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.statusBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.widthIn
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.BasicText
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableFloatStateOf
import androidx.compose.runtime.mutableLongStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.draw.rotate
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.drawscope.scale
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.nestedscroll.NestedScrollConnection
import androidx.compose.ui.input.nestedscroll.NestedScrollSource
import androidx.compose.ui.input.nestedscroll.nestedScroll
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.semantics.LiveRegionMode
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.heading
import androidx.compose.ui.semantics.liveRegion
import androidx.compose.ui.semantics.semantics
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Velocity
import androidx.compose.ui.unit.dp
import app.opentodo.Haptic
import kotlinx.coroutines.launch

private val SPRING = Tokens.Ease.SPRING.let { CubicBezierEasing(it.x1, it.y1, it.x2, it.y2) }
private val CALM = Tokens.Ease.CALM.let { CubicBezierEasing(it.x1, it.y1, it.x2, it.y2) }

/** Plays one of the haptic kinds (`tick`, `success`, `warning`, `error`, `selection`) as the shell already maps them. */
@Composable
fun rememberHaptics(): (String) -> Unit {
    val view = LocalView.current
    return remember(view) { { kind: String -> view.performHapticFeedback(Haptic.constant(kind, Build.VERSION.SDK_INT)) } }
}

/**
 * PAPER theme uses a clean flat paper sheet with no decorative header gradients.
 * Kept as a no-op composable so existing call sites stay source-compatible.
 */
@Composable
fun PageGlow(modifier: Modifier = Modifier, hue: Color? = null) {
    // Intentionally empty: PAPER forbids header wash gradients.
}

/**
 * PAPER 68x68 thin line title icon (viewBox 0..60, stroke 1.32, round cap/join, fit x 10..50, y 5..55,
 * offset -10dp left) drawn above the page heading using straight lines and circles only.
 */
@Composable
fun PaperTitleIcon(title: String, modifier: Modifier = Modifier) {
    val color = Kit.current.color("textStrong")
    val kind = remember(title) {
        val k = title.lowercase()
        when {
            k.contains("today") || k.contains("오늘") -> "today"
            k.contains("inbox") || k.contains("받은") -> "inbox"
            k.contains("upcoming") || k.contains("예정") || k.contains("calendar") || k.contains("캘린더") -> "calendar"
            k.contains("project") || k.contains("프로젝트") -> "projects"
            k.contains("note") || k.contains("노트") || k.contains("메모") -> "notes"
            else -> "default"
        }
    }
    Canvas(modifier.offset(x = (-10).dp).size(68.dp)) {
        val u = size.minDimension / 60f
        val stroke = Stroke(width = 1.32f * u, cap = StrokeCap.Round, join = androidx.compose.ui.graphics.StrokeJoin.Round)
        fun pt(x: Float, y: Float) = Offset(x * u, y * u)
        when (kind) {
            "today" -> {
                drawCircle(color, 10f * u, pt(30f, 30f), style = stroke)
                drawLine(color, pt(30f, 9f), pt(30f, 15f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(30f, 45f), pt(30f, 51f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(11f, 30f), pt(17f, 30f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(43f, 30f), pt(49f, 30f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(16.5f, 16.5f), pt(20.5f, 20.5f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(39.5f, 39.5f), pt(43.5f, 43.5f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(43.5f, 16.5f), pt(39.5f, 20.5f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(20.5f, 39.5f), pt(16.5f, 43.5f), stroke.width, StrokeCap.Round)
            }
            "inbox" -> {
                drawLine(color, pt(12f, 32f), pt(12f, 48f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(12f, 48f), pt(48f, 48f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(48f, 48f), pt(48f, 32f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(12f, 32f), pt(22f, 32f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(38f, 32f), pt(48f, 32f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(22f, 32f), pt(25f, 38f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(25f, 38f), pt(35f, 38f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(35f, 38f), pt(38f, 32f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(30f, 11f), pt(30f, 28f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(23f, 22f), pt(30f, 29f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(30f, 29f), pt(37f, 22f), stroke.width, StrokeCap.Round)
            }
            "calendar" -> {
                drawRect(color, pt(12f, 14f), androidx.compose.ui.geometry.Size(36f * u, 36f * u), style = stroke)
                drawLine(color, pt(12f, 24f), pt(48f, 24f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(22f, 9f), pt(22f, 17f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(38f, 9f), pt(38f, 17f), stroke.width, StrokeCap.Round)
                drawCircle(color, 2f * u, pt(22f, 33f), style = stroke)
                drawCircle(color, 2f * u, pt(30f, 33f), style = stroke)
                drawCircle(color, 2f * u, pt(38f, 33f), style = stroke)
            }
            "projects" -> {
                drawLine(color, pt(12f, 15f), pt(26f, 15f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(26f, 15f), pt(30f, 20f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(30f, 20f), pt(48f, 20f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(48f, 20f), pt(48f, 48f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(48f, 48f), pt(12f, 48f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(12f, 48f), pt(12f, 15f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(18f, 30f), pt(42f, 30f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(18f, 38f), pt(36f, 38f), stroke.width, StrokeCap.Round)
            }
            "notes" -> {
                drawRect(color, pt(14f, 9f), androidx.compose.ui.geometry.Size(32f * u, 42f * u), style = stroke)
                drawLine(color, pt(20f, 20f), pt(40f, 20f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(20f, 29f), pt(40f, 29f), stroke.width, StrokeCap.Round)
                drawLine(color, pt(20f, 38f), pt(33f, 38f), stroke.width, StrokeCap.Round)
            }
            else -> {
                drawCircle(color, 4f * u, pt(17f, 18f), style = stroke)
                drawLine(color, pt(26f, 18f), pt(48f, 18f), stroke.width, StrokeCap.Round)
                drawCircle(color, 4f * u, pt(17f, 30f), style = stroke)
                drawLine(color, pt(26f, 30f), pt(48f, 30f), stroke.width, StrokeCap.Round)
                drawCircle(color, 4f * u, pt(17f, 42f), style = stroke)
                drawLine(color, pt(26f, 42f), pt(42f, 42f), stroke.width, StrokeCap.Round)
            }
        }
    }
}

/**
 * A page's large title with its 68dp thin SVG-style title icon and lead line (PAPER 26/700, 20dp gutter).
 */
@Composable
fun PageTitle(title: String, modifier: Modifier = Modifier, lead: String? = null, mark: Color? = null) {
    val kit = Kit.current
    Column(modifier.fillMaxWidth().padding(start = Tokens.Space.PAGE_GUTTER.dp, end = Tokens.Space.PAGE_GUTTER.dp, top = 4.dp, bottom = 16.dp)) {
        if (title.isNotEmpty()) PaperTitleIcon(title)
        if (mark == null) BasicText(title, Modifier.semantics { heading() }, style = kit.text(Tokens.Type.DISPLAY, "textStrong"))
        else Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            Box(Modifier.size(12.dp).background(mark, CircleShape))
            BasicText(title, Modifier.semantics { heading() }, style = kit.text(Tokens.Type.DISPLAY, "textStrong"))
        }
        if (lead != null) BasicText(lead, Modifier.padding(top = 4.dp), style = kit.text(Tokens.Type.BODY, "muted"))
    }
}

/**
 * The phone's page bar (`PhoneHeader`): clear over the accent light at the top; once the large
 * title has scrolled away ([shown]), frosted with a hairline and the title in the middle, fading in
 * over the ui duration. The web bar is the canvas at 85 % over a 24 px blur; a view cannot blur what
 * lies behind it here, so the canvas is at [PAGE_BAR_FROST] instead, where rows passing under read as a shade.
 */
/** The frosted bar's canvas opacity without a backdrop blur (the web's 85 % reads as see-through without one). */
const val PAGE_BAR_FROST = 0.94f

@Composable
fun PageHeader(title: String, shown: Boolean, modifier: Modifier = Modifier, leading: @Composable () -> Unit = {}, trailing: @Composable () -> Unit = {}) {
    val kit = Kit.current
    val reduced = rememberReducedMotion()
    val t by animateFloatAsState(if (shown) 1f else 0f, tween(if (reduced) 0 else Tokens.Duration.UI, easing = CALM), label = "bar")
    val canvas = kit.color("canvas")
    val hairline = kit.color("borderSoft")
    Row(
        modifier
            .fillMaxWidth()
            .drawBehind {
                drawRect(canvas.copy(alpha = PAGE_BAR_FROST * t))
                drawLine(hairline.copy(alpha = hairline.alpha * t), Offset(0f, size.height - 0.5f), Offset(size.width, size.height - 0.5f), 1f)
            }
            .statusBarsPadding()
            .heightIn(min = 48.dp)
            .padding(horizontal = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box { leading() }
        BasicText(
            title,
            Modifier.weight(1f).graphicsLayer { alpha = t }.semantics { if (!shown) contentDescription = "" },
            style = kit.text(Tokens.Type.TITLE, "textStrong").copy(textAlign = androidx.compose.ui.text.style.TextAlign.Center),
            maxLines = 1,
            overflow = TextOverflow.Ellipsis,
        )
        Row(verticalAlignment = Alignment.CenterVertically) { trailing() }
    }
}

/**
 * A bottom sheet (`sheet-drag-dismiss`): the surface with the popover radius on top of a scrim, a
 * handle, and the content above the keyboard. Dragged down from the handle or the header it
 * follows the finger and closes past 80 dp or on a flick, else springs back; under reduced motion
 * it does not follow and closes on the same release. A sheet that is not [dismissible] has no
 * handle and does not move. [onDismiss] is the same close as a tap on the scrim.
 *
 * With [dialogWidth] (a tablet, native-tablet-android D6) it is a centred dialog that wide instead,
 * rounded on all corners and anchored to the top third of the window: no handle and no drag.
 */
@Composable
fun Sheet(onDismiss: () -> Unit, modifier: Modifier = Modifier, dismissible: Boolean = true, dialogWidth: Int? = null, header: @Composable () -> Unit = {}, content: @Composable () -> Unit) {
    if (dialogWidth != null) return SheetDialog(onDismiss, modifier, dismissible, dialogWidth, header, content)
    val kit = Kit.current
    val reduced = rememberReducedMotion()
    val density = LocalDensity.current
    val scope = rememberCoroutineScope()
    val offset = remember { Animatable(0f) }
    var travel by remember { mutableFloatStateOf(0f) }
    var lastMove by remember { mutableLongStateOf(0L) }
    val dismiss by rememberUpdatedState(onDismiss)
    val shape = RoundedCornerShape(topStart = Tokens.Radius.POPOVER.dp, topEnd = Tokens.Radius.POPOVER.dp)
    val drag = Modifier.draggable(
        rememberDraggableState { delta ->
            travel += with(density) { delta.toDp().value }
            lastMove = SystemClock.uptimeMillis()
            if (!reduced) scope.launch { offset.snapTo(Gestures.Sheet.offset(travel)) }
        },
        Orientation.Vertical,
        enabled = dismissible,
        onDragStarted = { travel = 0f },
        onDragStopped = { velocity ->
            val speed = with(density) { velocity.toDp().value } / 1000f
            if (Gestures.Sheet.closes(travel, speed, SystemClock.uptimeMillis() - lastMove)) dismiss()
            else offset.animateTo(0f, tween(Tokens.Duration.EMPHASIS, easing = SPRING))
        },
    )
    Box(Modifier.fillMaxSize()) {
        Box(
            Modifier.fillMaxSize().background(kit.color("scrim"))
                .clickable(remember { MutableInteractionSource() }, null, enabled = dismissible, onClick = { dismiss() }),
        )
        Column(
            modifier
                .align(Alignment.BottomCenter)
                .fillMaxWidth()
                .graphicsLayer { translationY = with(density) { offset.value.dp.toPx() } }
                .background(kit.color("surface"), shape)
                .navigationBarsPadding()
                .imePadding(),
        ) {
            Column(drag) {
                if (dismissible) {
                    Box(Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 4.dp), contentAlignment = Alignment.Center) {
                        Box(Modifier.width(36.dp).height(4.dp).background(kit.color("borderInput"), RoundedCornerShape(2.dp)))
                    }
                }
                // The header keeps the sheet's 16 dp inset, so a title lines up with the rows below it.
                Box(Modifier.padding(horizontal = 16.dp)) { header() }
            }
            content()
        }
    }
}

@Composable
private fun SheetDialog(onDismiss: () -> Unit, modifier: Modifier, dismissible: Boolean, width: Int, header: @Composable () -> Unit, content: @Composable () -> Unit) {
    val kit = Kit.current
    BoxWithConstraints(Modifier.fillMaxSize()) {
        Box(
            Modifier.fillMaxSize().background(kit.color("scrim"))
                .clickable(remember { MutableInteractionSource() }, null, enabled = dismissible, onClick = onDismiss),
        )
        Column(
            modifier
                .align(Alignment.TopCenter)
                .padding(top = maxHeight * DIALOG_TOP, start = 16.dp, end = 16.dp)
                .widthIn(max = width.dp)
                .fillMaxWidth()
                .background(kit.color("surface"), RoundedCornerShape(Tokens.Radius.POPOVER.dp))
                // A touch on the dialog is the dialog's, never the scrim's close behind it.
                .pointerInput(Unit) { awaitEachGesture { awaitFirstDown(requireUnconsumed = false) } }
                .padding(top = 8.dp),
        ) {
            Box(Modifier.padding(horizontal = 16.dp)) { header() }
            content()
        }
    }
}

/** Where a dialog's top sits, as a share of the window's height: its body is in the top third. */
private const val DIALOG_TOP = 0.15f

/** The width from which a sheet is a centred dialog, and that dialog's width (native-tablet-android D6). */
const val DIALOG_FROM_DP = 600
const val DIALOG_DP = 560

/**
 * Pull down to sync (`pull-to-sync`): a list pulled down from its top past the threshold asks
 * [onSync] once on release; the mark follows the pull (damped), stays while [syncing] and is
 * announced as [syncingLabel]. Under reduced motion the mark appears in place and does not turn.
 * It never reloads anything: the content keeps its state and scroll.
 */
@Composable
fun PullToSync(syncing: Boolean, onSync: () -> Unit, syncingLabel: String, modifier: Modifier = Modifier, content: @Composable BoxScope.() -> Unit) {
    val kit = Kit.current
    val reduced = rememberReducedMotion()
    val density = LocalDensity.current
    var pull by remember { mutableFloatStateOf(0f) }
    val busy by rememberUpdatedState(syncing)
    val sync by rememberUpdatedState(onSync)
    val connection = remember(density) {
        object : NestedScrollConnection {
            override fun onPreScroll(available: Offset, source: NestedScrollSource): Offset {
                // Pushing back up first takes the pull back.
                if (pull > 0f && available.y < 0f) {
                    val back = maxOf(available.y, -with(density) { pull.dp.toPx() })
                    pull += with(density) { back.toDp().value }
                    return Offset(0f, back)
                }
                return Offset.Zero
            }

            override fun onPostScroll(consumed: Offset, available: Offset, source: NestedScrollSource): Offset {
                // What the list could not scroll down at its top is the pull.
                if (source == NestedScrollSource.UserInput && available.y > 0f && !busy) {
                    pull += with(density) { available.y.toDp().value }
                    return Offset(0f, available.y)
                }
                return Offset.Zero
            }

            override suspend fun onPreFling(available: Velocity): Velocity {
                if (pull > 0f) {
                    if (Gestures.Pull.fires(Gestures.Pull.offset(pull)) && !busy) sync()
                    pull = 0f
                }
                return Velocity.Zero
            }
        }
    }
    val travel = Gestures.Pull.offset(pull)
    Box(modifier.nestedScroll(connection)) {
        content()
        if (travel > 0f || syncing) {
            val turning = syncing && !reduced
            val angle = if (turning) rememberInfiniteTransition(label = "sync").animateFloat(0f, 360f, infiniteRepeatable(tween(800, easing = LinearEasing)), label = "turn").value else travel / Gestures.Pull.THRESHOLD * 270f
            val y = if (reduced || syncing) Gestures.Pull.THRESHOLD / 2 else travel / 2
            val accent = kit.color("accent")
            Box(
                Modifier.align(Alignment.TopCenter).offset(y = y.dp).size(32.dp)
                    .background(kit.color("surface"), RoundedCornerShape(16.dp))
                    .semantics { if (syncing) { contentDescription = syncingLabel; liveRegion = LiveRegionMode.Polite } },
                contentAlignment = Alignment.Center,
            ) {
                Canvas(Modifier.size(18.dp).rotate(if (reduced) 0f else angle)) {
                    val sweep = if (syncing) 270f else (travel / Gestures.Pull.THRESHOLD).coerceAtMost(1f) * 270f
                    drawArc(accent, -90f, sweep, false, style = Stroke(2.dp.toPx(), cap = StrokeCap.Round))
                }
            }
        }
    }
}

