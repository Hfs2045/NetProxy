package com.fanjv.netproxy.feature.dashboard.presentation

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Image
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.*
import androidx.compose.foundation.text.BasicText
import androidx.compose.foundation.text.TextAutoSize
import androidx.compose.runtime.*
import androidx.compose.runtime.saveable.rememberSaveable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithCache
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Rect
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.layout.layout
import androidx.compose.ui.semantics.Role
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.em
import androidx.compose.ui.unit.offset
import androidx.compose.ui.unit.sp
import com.fanjv.netproxy.shared.resources.*
import org.jetbrains.compose.resources.painterResource
import org.jetbrains.compose.resources.stringResource
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin
import kotlin.random.Random

private val gold = Color(0xFFFFCE70)
private val ivory = Color(0xFFFFE8AE)

@Composable
internal fun NewYearHeader(year: Int, onCelebrate: () -> Unit) {
    BoxWithConstraints(
        Modifier.layout { measurable, constraints ->
            val edge = 12.dp.roundToPx()
            val child = measurable.measure(constraints.offset(horizontal = edge * 2))
            layout(child.width - edge * 2, child.height) { child.place(-edge, 0) }
        }.fillMaxWidth().clickable(
            interactionSource = null, indication = null, role = Role.Button,
            onClickLabel = stringResource(Res.string.dashboard_fireworks), onClick = onCelebrate,
        ),
    ) {
        val height = (maxWidth / 2.25f).coerceIn(136.dp, 222.dp)
        val captionWidth = maxWidth * 0.37f
        val greeting = stringResource(Res.string.dashboard_new_year)
        Box(Modifier.fillMaxWidth().height(height)) {
            Image(
                painterResource(Res.drawable.new_year_lantern), null, contentScale = ContentScale.FillHeight,
                alignment = Alignment.CenterEnd, modifier = Modifier.matchParentSize()
                    .graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }.drawWithCache {
                    val edge = size.width - size.height * 2.25f
                    val seam = if (edge > 0) Brush.horizontalGradient(
                        0f to Color.Transparent, 0.33f to Color.Black, 0.92f to Color.Black, 1f to Color.Transparent,
                        startX = edge, endX = size.width,
                    ) else null
                    val fade = Brush.verticalGradient(
                        0f to Color.Transparent, 0.11f to Color.Black,
                        0.74f to Color.Black, 1f to Color.Transparent,
                    )
                    onDrawWithContent {
                        drawContent()
                        if (seam != null) drawRect(seam, blendMode = BlendMode.DstIn)
                        drawRect(fade, blendMode = BlendMode.DstIn)
                    }
                },
            )
            Column(
                Modifier.align(Alignment.CenterStart).fillMaxWidth(0.59f),
                horizontalAlignment = Alignment.CenterHorizontally,
            ) {
                if (year == 2027) {
                    Image(
                        painterResource(Res.drawable.new_year_2027), year.toString(),
                        modifier = Modifier.fillMaxWidth(0.81f).height(height * 0.44f),
                    )
                } else {
                    BasicText(year.toString(), style = TextStyle(color = gold, fontSize = 46.sp, fontFamily = FontFamily.Serif))
                }
                Row(
                    Modifier.fillMaxWidth(0.78f).padding(top = 10.dp),
                    verticalAlignment = Alignment.CenterVertically,
                    horizontalArrangement = Arrangement.spacedBy(9.dp),
                ) {
                    GoldRule(Modifier.weight(1f))
                    BasicText(
                        greeting,
                        modifier = Modifier.widthIn(max = captionWidth).heightIn(max = 29.dp),
                        style = TextStyle(color = ivory, fontFamily = FontFamily.Serif, lineHeight = 1.25.em),
                        autoSize = TextAutoSize.StepBased(minFontSize = 8.sp, maxFontSize = 18.sp),
                        maxLines = 1,
                    )
                    GoldRule(Modifier.weight(1f).graphicsLayer { scaleX = -1f })
                }
            }
        }
    }
}

@Composable
private fun GoldRule(modifier: Modifier) {
    Spacer(modifier.height(10.dp).drawWithCache {
        val line = Brush.horizontalGradient(listOf(gold.copy(alpha = 0f), gold))
        val width = 0.65.dp.toPx()
        val end = Offset(size.width - 3.dp.toPx(), size.height / 2)
        val star = Path().apply { sparkle(end, 3.dp.toPx()) }
        onDrawBehind {
            drawLine(line, Offset(0f, center.y), end, width)
            drawPath(star, gold)
        }
    })
}

private fun Path.sparkle(center: Offset, radius: Float) {
    val (x, y) = center
    moveTo(x, y - radius)
    quadraticTo(x, y, x + radius * 0.8f, y)
    quadraticTo(x, y, x, y + radius)
    quadraticTo(x, y, x - radius * 0.8f, y)
    quadraticTo(x, y, x, y - radius)
    close()
}

internal fun Modifier.goldenTide(moon: Boolean) = drawWithCache {
    val w = size.width
    val h = size.height
    val length = minOf(106.dp.toPx(), w * 0.61f)
    val cx = w - length * 0.38f
    val cy = h * (if (moon) 0.34f else 0.45f)
    val radius = minOf(10.dp.toPx(), length * 0.105f)
    val accent = if (moon) ivory else gold
    val sky = Path().apply {
        if (moon) {
            arcTo(Rect(Offset(cx, cy), radius), 12f, 248f, true)
            cubicTo(cx - radius * 0.68f, cy, cx + radius * 0.28f, cy + radius * 0.52f, cx + radius * 0.98f, cy + radius * 0.21f)
            close()
            sparkle(Offset(cx + radius * 1.45f, cy - radius * 0.95f), radius * 0.24f)
            sparkle(Offset(cx - radius * 1.75f, cy - radius * 0.44f), radius * 0.32f)
        } else {
            addOval(Rect(Offset(cx, cy), radius))
        }
    }
    val waves = Path().apply {
        repeat(13) { i ->
            val p = i / 12f
            moveTo(w - length, h * (0.53f + 0.52f * p))
            cubicTo(w - length * 0.58f, h * (1.04f - 0.45f * p),
                w - length * 0.28f, h * (if (moon) 0.25f + p else 0.97f - 0.36f * p),
                w + 1f, h * (if (moon) 0.65f + 0.33f * p else 0.34f + p * 0.52f))
        }
    }
    val ink = Brush.horizontalGradient(listOf(Color.Transparent, accent.copy(alpha = 0.48f)), w - length, w)
    val pen = Stroke(0.55.dp.toPx())
    onDrawBehind {
        drawPath(sky, accent, alpha = 0.86f)
        drawPath(waves, ink, style = pen)
    }
}

@Composable
internal fun NewYearFireworks(year: Int, replay: Int) {
    var played by rememberSaveable(year) { mutableStateOf(false) }
    val progress = remember(year) { Animatable(if (played) 1f else 0f) }
    LaunchedEffect(progress, replay) {
        if (!played || replay != 0) {
            played = true
            progress.snapTo(0f)
            progress.animateTo(1f, tween(4400, easing = LinearEasing))
        }
    }
    val finished by remember(progress) { derivedStateOf { progress.value >= 1f } }
    if (finished) return
    Spacer(Modifier.fillMaxSize().graphicsLayer().drawWithCache {
        val trail = Path()
        val sparks = Path()
        val stroke = Stroke(0.8.dp.toPx(), cap = StrokeCap.Round)
        val random = Random(7)
        val rays = List(72) { i ->
            val angle = (i + random.nextFloat() * 0.65f) * 2 * PI / 72
            val length = (if (i % 2 == 0) 0.69f else 0.28f) + random.nextFloat() * 0.31f
            Offset(cos(angle).toFloat(), sin(angle).toFloat()) * length
        }
        val dust = List(86) { Offset(random.nextFloat(), random.nextFloat()) }
        onDrawBehind {
            val time = progress.value
            if (time >= 1f) return@onDrawBehind
            fun burst(x: Float, y: Float, radius: Float, delay: Float, color: Color) {
                val t = (time - delay) / 0.46f
                if (t <= 0f || t >= 1f) return
                val center = Offset(size.width * x, size.height * y)
                val r = radius * size.minDimension
                if (t < 0.23f) {
                    val p = t / 0.23f
                    val base = Offset((x + (0.5f - x) * 0.23f) * size.width, size.height * 0.92f)
                    val tip = center + (base - center) * ((1 - p) * (1 - p))
                    repeat(13) { i ->
                        drawCircle(color, stroke.width, tip + (base - center) * (i * 0.013f), 1f - i / 13f)
                    }
                    drawCircle(ivory, 1.8.dp.toPx(), tip)
                    return
                }
                val p = (t - 0.23f) / 0.77f
                val reach = 1 - (1 - p) * (1 - p) * (1 - p)
                val fall = Offset(0f, r * 0.45f * p * p)
                val alpha = 1 - p * p
                trail.rewind()
                sparks.rewind()
                for (i in rays.indices) {
                    val ray = rays[i] * (r * reach)
                    val tip = center + ray + fall
                    val start = center + ray * (0.12f + p * 0.71f) + fall * p
                    trail.moveTo(start.x, start.y)
                    val mid = center + ray * (0.67f + p * 0.31f) + fall * p
                    trail.quadraticTo(mid.x, mid.y, tip.x, tip.y)
                    val shine = 0.75f + 0.25f * sin(i + p * 16f)
                    if (i % 9 == 0) sparks.sparkle(tip, stroke.width * shine * 4f)
                    else drawCircle(color, stroke.width * shine * 1.35f, tip, alpha)
                }
                drawPath(trail, color, alpha = alpha * 0.65f, style = stroke)
                sparks.sparkle(center, (1 - p) * 0.17f * r)
                drawPath(sparks, ivory, alpha)
            }
            burst(0.55f, 0.26f, 0.16f, 0f, gold)
            burst(0.91f, 0.41f, 0.18f, 0.13f, Color(0xFFFFAD76))
            burst(0.53f, 0.13f, 0.17f, 0.25f, ivory)
            burst(0.12f, 0.48f, 0.16f, 0.42f, Color(0xFFFFB478))
            burst(0.52f, 0.82f, 0.2f, 0.51f, gold)
            sparks.rewind()
            dust.forEachIndexed { i, point ->
                val y = (time * 1.25f - point.y * 0.37f)
                val x = point.x + sin(i + time * 7f) * 0.046f
                sparks.sparkle(Offset(x * size.width, y * size.height), (1.7f + sin(i + time * 24f)).dp.toPx())
            }
            drawPath(sparks, ivory, sin(time * PI).toFloat() * 0.9f)
        }
    })
}
