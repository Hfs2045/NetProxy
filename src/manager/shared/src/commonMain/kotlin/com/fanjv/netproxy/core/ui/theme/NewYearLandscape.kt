package com.fanjv.netproxy.core.ui.theme

import androidx.compose.foundation.Image
import androidx.compose.foundation.layout.*
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawWithCache
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.BlendMode
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.CompositingStrategy
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.ContentScale
import androidx.compose.ui.unit.dp
import com.fanjv.netproxy.shared.resources.Res
import com.fanjv.netproxy.shared.resources.new_year_mountains
import org.jetbrains.compose.resources.painterResource
import top.yukonga.miuix.kmp.theme.MiuixTheme
import kotlin.math.PI
import kotlin.math.cos
import kotlin.math.sin
import kotlin.random.Random

@Composable
internal fun homeSurface(primary: Boolean = true): Color =
    if (primary && LocalNewYear.current != null) Color.Transparent else MiuixTheme.colorScheme.surface

@Composable
internal fun NewYearLandscape() {
    BoxWithConstraints(Modifier.fillMaxSize().drawWithCache {
        val silk = Brush.linearGradient(
            0f to Color(0xFF4E0006), 0.22f to Color(0xFF9E1116),
            0.47f to Color(0xFF560512), 0.68f to Color(0xFF34060D), 1f to Color(0xFF210309),
            end = Offset(size.width * 0.58f, size.height),
        )
        val w = size.width
        val h = size.height
        val random = Random(12)
        val threads = Path().apply {
            repeat(19) { i ->
                val f = i / 18f
                moveTo(-w * 0.1f, h * (0.36f + f * 0.23f))
                cubicTo(w * 0.28f, h * (0.68f - f * 0.33f), w * 0.82f, h * 0.65f, w * 1.12f, h * (0.1f + f * 0.08f))
            }
        }
        val gold = Color(0xFFFFCA78)
        val dust = List(160) { Offset(random.nextFloat() * w, random.nextFloat() * h) }
        val pen = Stroke(0.4.dp.toPx())
        val fireworks = Path().apply {
            fun flower(center: Offset, r: Float, n: Int) {
                for (i in 0 until n) {
                    val angle = i * PI * 2 / n
                    val ray = Offset(cos(angle).toFloat(), sin(angle).toFloat()) * r
                    val tip = center + ray * (if (i % 2 == 0) 1f else 0.65f)
                    val start = center + ray * (if (i % 2 == 0) 0.31f else 0.13f)
                    moveTo(start.x, start.y)
                    lineTo(tip.x, tip.y)
                    val spark = tip + ray * 0.12f
                    moveTo(spark.x, spark.y)
                    lineTo(spark.x + ray.x * 0.055f, spark.y + ray.y * 0.055f)
                }
            }
            flower(Offset(w - 104.dp.toPx(), 66.dp.toPx()), 42.dp.toPx(), 52)
            flower(Offset(w - 169.dp.toPx(), 40.dp.toPx()), 18.dp.toPx(), 32)
        }
        onDrawBehind {
            drawRect(silk)
            drawPath(fireworks, gold, alpha = 0.58f, style = pen)
            drawPath(threads, gold, alpha = 0.18f, style = pen)
            dust.forEachIndexed { i, spot ->
                drawCircle(gold, (if (i % 7 == 0) 0.85.dp else 0.45.dp).toPx(), spot, alpha = 0.44f)
            }
        }
    }) {
        val landscape = minOf(maxWidth * 0.54f, maxHeight * 0.68f)
        val horizon = if (maxWidth < 700.dp) 48.dp else 0.dp
        Image(
            painterResource(Res.drawable.new_year_mountains), null,
            contentScale = ContentScale.FillBounds,
            modifier = Modifier.align(Alignment.BottomCenter)
                .padding(bottom = horizon)
                .fillMaxWidth().height(landscape)
                .graphicsLayer { compositingStrategy = CompositingStrategy.Offscreen }
                .drawWithCache {
                    val dawn = Brush.verticalGradient(
                        0f to Color.Transparent, 0.42f to Color.Black,
                        0.82f to Color.Black, 1f to Color.Transparent,
                    )
                    onDrawWithContent { drawContent(); drawRect(dawn, blendMode = BlendMode.DstIn) }
                }
        )
    }
}
