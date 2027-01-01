package com.fanjv.netproxy.feature.proxy.presentation

import androidx.compose.foundation.ExperimentalFoundationApi
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalDensity
import org.jetbrains.compose.resources.stringResource
import androidx.compose.ui.semantics.contentDescription
import androidx.compose.ui.semantics.semantics
import com.fanjv.netproxy.core.ui.component.platformNoFontPadding
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.LineHeightStyle
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import com.fanjv.netproxy.shared.resources.*
import androidx.compose.ui.semantics.selected
import com.fanjv.netproxy.core.ui.component.AppContentCard
import top.yukonga.miuix.kmp.basic.CircularProgressIndicator
import top.yukonga.miuix.kmp.basic.Icon
import top.yukonga.miuix.kmp.basic.Text
import top.yukonga.miuix.kmp.icon.MiuixIcons
import top.yukonga.miuix.kmp.icon.symbol.Ok
import top.yukonga.miuix.kmp.symbol.toImageVector
import top.yukonga.miuix.kmp.theme.MiuixTheme
import top.yukonga.miuix.kmp.theme.MiuixTheme.colorScheme

/** 单个节点卡片，只负责展示和把点击事件交给列表容器。 */
@OptIn(ExperimentalFoundationApi::class)
@Composable
fun PolicyNodeCard(
    title: String,
    protocol: String,
    latency: String? = null,
    speed: String? = null,
    flag: String? = null,
    selected: Boolean,
    enabled: Boolean,
    itemSize: Int,
    onClick: () -> Unit,
    onLongClick: (() -> Unit)? = null,
    // 长按测速独立于能否选中：节点可能不可选，但仍然可以测带宽。
    longClickEnabled: Boolean = true,
    // 该节点正在测带宽，此时显示进度圈而不是文字。
    speedTesting: Boolean = false,
) {
    val cornerRadius = when (itemSize) {
        1 -> 12.dp
        2 -> 8.dp
        else -> 16.dp
    }
    val innerPadding = when (itemSize) {
        1 -> 12.dp
        2 -> 8.dp
        else -> 16.dp
    }
    val titleFontSize = when (itemSize) {
        1 -> 13
        2 -> 12
        else -> 14
    }
    val detailFontSize = when (itemSize) {
        1 -> 11
        2 -> 10
        else -> 12
    }
    val lineHeightStyle = LineHeightStyle(
        alignment = LineHeightStyle.Alignment.Center,
        trim = LineHeightStyle.Trim.None
    )
    val titleStyle = MiuixTheme.textStyles.body1.copy(
        fontSize = titleFontSize.sp,
        lineHeight = (titleFontSize + 6).sp,
        platformStyle = platformNoFontPadding(),
        lineHeightStyle = lineHeightStyle
    )
    val detailStyle = MiuixTheme.textStyles.body2.copy(
        fontSize = detailFontSize.sp,
        lineHeight = (detailFontSize + 6).sp,
        platformStyle = platformNoFontPadding(),
        lineHeightStyle = lineHeightStyle
    )
    val valueStyle = detailStyle.copy(fontSize = (detailFontSize - 1).sp)
    val density = LocalDensity.current
    val titleHeight = with(density) { titleStyle.lineHeight.toDp() }
    val detailHeight = with(density) { detailStyle.lineHeight.toDp() }
    AppContentCard(
        modifier = Modifier.fillMaxWidth().semantics { this.selected = selected },
        cornerRadius = cornerRadius,
        insideMargin = PaddingValues(0.dp),
        selected = selected,
        onClick = if (enabled) onClick else null,
        onLongPress = if (longClickEnabled) onLongClick else null,
    ) {
        Column(modifier = Modifier
            .fillMaxWidth()
            .padding(innerPadding)) {
            // 内容槽独立于文字度量，避免中文、emoji 和测速状态改变卡片高度。
            Row(
                modifier = Modifier.height(titleHeight),
                verticalAlignment = Alignment.CenterVertically
            ) {
                // 国旗 emoji 排在节点名前面。
                if (!flag.isNullOrEmpty()) {
                    Text(
                        text = flag,
                        color = colorScheme.onSurface,
                        style = titleStyle,
                        maxLines = 1,
                    )
                    Spacer(Modifier.width(4.dp))
                }
                Text(
                    text = title,
                    modifier = Modifier.weight(1f),
                    color = if (selected) colorScheme.primary else colorScheme.onSurface,
                    style = titleStyle,
                    maxLines = 1,
                    overflow = TextOverflow.Ellipsis
                )
                if (selected) {
                    Icon(
                        imageVector = MiuixIcons.Symbol.Ok.toImageVector(),
                        contentDescription = null,
                        modifier = Modifier.padding(start = 6.dp).size(14.dp),
                        tint = colorScheme.primary,
                    )
                }
            }
            Spacer(Modifier.height(if (itemSize == 0) 8.dp else if (itemSize == 1) 4.dp else 2.dp))
            Row(
                modifier = Modifier.fillMaxWidth().height(detailHeight),
                verticalAlignment = Alignment.CenterVertically
            ) {
                if (protocol.isNotBlank()) {
                    Text(
                        text = protocol,
                        modifier = Modifier.weight(1f),
                        color = colorScheme.onSurfaceVariantActions,
                        style = detailStyle,
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                } else {
                    Spacer(Modifier.weight(1f))
                }
                if (speedTesting) {
                    val label = stringResource(Res.string.speed_testing)
                    CircularProgressIndicator(
                        modifier = Modifier.padding(start = 8.dp).semantics { contentDescription = label },
                        size = 12.dp,
                        strokeWidth = 1.5.dp,
                    )
                } else if (speed != null) {
                    Text(
                        text = speed,
                        modifier = Modifier.padding(start = 8.dp),
                        color = speedColor(speed),
                        style = valueStyle.copy(fontWeight = FontWeight.Medium),
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
                if (latency == "testing...") {
                    val label = stringResource(Res.string.latency_testing)
                    CircularProgressIndicator(
                        modifier = Modifier.padding(start = 8.dp).semantics { contentDescription = label },
                        size = 12.dp,
                        strokeWidth = 1.5.dp,
                    )
                } else if (latency != null) {
                    Text(
                        text = latencyLabel(latency),
                        modifier = Modifier.padding(start = 8.dp),
                        color = latencyColor(latency),
                        style = valueStyle.copy(fontWeight = FontWeight.Medium),
                        maxLines = 1,
                        overflow = TextOverflow.Ellipsis
                    )
                }
            }
        }
    }
}

@Composable
private fun latencyLabel(value: String): String = when (value) {
    "failed" -> stringResource(Res.string.latency_failed)
    else -> "$value ms"
}

@Composable
private fun speedColor(value: String): Color = when {
    value.contains("Mbps") -> {
        val mbps = value.removeSuffix(" Mbps").toDoubleOrNull() ?: 0.0
        when {
            mbps >= 50 -> Color(0xFF32A852)
            mbps >= 10 -> Color(0xFFE39A20)
            else -> if (MiuixTheme.isDynamicColor) colorScheme.error else Color(0xFFF05252)
        }
    }
    // 其余都是测速失败的说明文字，用错误色标出。
    else -> if (MiuixTheme.isDynamicColor) colorScheme.error else Color(0xFFF05252)
}

@Composable
private fun latencyColor(value: String): Color = when (value) {
    "failed" -> if (MiuixTheme.isDynamicColor) colorScheme.error else Color(0xFFF72727)
    else -> when (value.toIntOrNull() ?: Int.MAX_VALUE) {
        in 0..799 -> Color(0xFF32A852)
        in 800..1499 -> Color(0xFFE39A20)
        else -> if (MiuixTheme.isDynamicColor) colorScheme.error else Color(0xFFF05252)
    }
}
