package com.fanjv.netproxy.feature.ip.presentation

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.PaddingValues
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.layout.padding
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.lifecycle.ViewModel
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import androidx.lifecycle.viewModelScope
import com.fanjv.netproxy.core.ui.UiText
import com.fanjv.netproxy.core.ui.component.AppBarButton
import com.fanjv.netproxy.core.ui.component.AppContentCard
import com.fanjv.netproxy.core.ui.component.ContentStatus
import com.fanjv.netproxy.core.ui.resolve
import com.fanjv.netproxy.core.ui.toUiText
import com.fanjv.netproxy.feature.ip.data.EgressInfo
import com.fanjv.netproxy.feature.ip.data.EgressRepository
import com.fanjv.netproxy.feature.settings.presentation.SettingsList
import kotlinx.coroutines.CancellationException
import kotlinx.coroutines.CoroutineScope
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.SupervisorJob
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.launch
import top.yukonga.miuix.kmp.basic.Text
import top.yukonga.miuix.kmp.theme.MiuixTheme

/** IP 页的界面状态。`error` 保留为 UiText，由界面层决定如何本地化渲染。 */
data class IpUiState(
    val info: EgressInfo? = null,
    val loading: Boolean = false,
    val error: UiText = UiText.Empty,
)

/** 出口 IP 状态机：进入页面自动查询一次，手动刷新时强制绕过宿主侧缓存。 */
class IpViewModel(
    private val repository: EgressRepository,
    scope: CoroutineScope = CoroutineScope(SupervisorJob() + Dispatchers.Main.immediate),
) : ViewModel(scope) {

    private val _state = MutableStateFlow(IpUiState())
    val state = _state.asStateFlow()

    fun load(force: Boolean = false) {
        if (_state.value.loading) return
        _state.value = _state.value.copy(loading = true, error = UiText.Empty)
        viewModelScope.launch {
            try {
                _state.value = IpUiState(info = repository.read(force))
            } catch (error: CancellationException) {
                throw error
            } catch (error: Exception) {
                _state.value = _state.value.copy(loading = false, error = error.toUiText())
            }
        }
    }
}

/** IP 页：出口 IP、归属、类型纯净度、测量信息四段。 */
@Composable
fun IpScreen(
    bottomPadding: Dp,
    isActive: Boolean,
    viewModel: IpViewModel,
) {
    val state by viewModel.state.collectAsStateWithLifecycle()
    LaunchedEffect(isActive) { if (isActive) viewModel.load(false) }
    val colorScheme = MiuixTheme.colorScheme

    SettingsList(
        title = "IP 信息",
        bottomBar = bottomPadding,
        actions = {
            AppBarButton(onClick = { viewModel.load(true) }, enabled = !state.loading) {
                Text(
                    text = "重新检测",
                    color = colorScheme.primary,
                    style = MiuixTheme.textStyles.body2,
                )
            }
        },
    ) {
        val info = state.info
        if (info == null) {
            item(key = "ip_status") {
                val error = state.error.resolve()
                ContentStatus(
                    padding = PaddingValues(top = 24.dp),
                    text = if (error.isNotEmpty()) error else "正在检测出口 IP…",
                    loading = state.loading || error.isEmpty(),
                    retryLabel = "重试",
                    onRetry = if (error.isEmpty()) null else ({ viewModel.load(true) }),
                )
            }
        } else {
            item(key = "ip_egress") { EgressSection(info) }
            item(key = "ip_owner") { OwnerSection(info) }
            item(key = "ip_type") { TypeSection(info) }
            item(key = "ip_measure") { MeasureSection(info) }
        }
    }
}

/** 一段标题 + 一张卡片，视觉上与设置页的分段卡片一致。 */
@Composable
private fun InfoSection(title: String, content: @Composable ColumnScope.() -> Unit) {
    Column(modifier = Modifier.fillMaxWidth().padding(top = 12.dp)) {
        Text(
            text = title,
            modifier = Modifier.padding(start = 14.dp, top = 8.dp, bottom = 6.dp),
            color = MiuixTheme.colorScheme.onSurfaceVariantSummary,
            style = MiuixTheme.textStyles.footnote1,
        )
        AppContentCard(
            modifier = Modifier.fillMaxWidth(),
            insideMargin = PaddingValues(horizontal = 16.dp, vertical = 12.dp),
            content = content,
        )
    }
}

/** 左标签右值的一行。 */
@Composable
private fun InfoRow(label: String, value: String) {
    Row(
        modifier = Modifier.fillMaxWidth().padding(vertical = 4.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Text(
            text = label,
            modifier = Modifier.weight(1f),
            color = MiuixTheme.colorScheme.onSurfaceSecondary,
            style = MiuixTheme.textStyles.body2,
        )
        Text(
            text = value,
            color = MiuixTheme.colorScheme.onSurface,
            style = MiuixTheme.textStyles.body2,
        )
    }
}

@Composable
private fun EgressSection(info: EgressInfo) {
    InfoSection("出口 IP") {
        // 国旗 emoji 排在 IP 文本前面，同一行显示。
        Row(verticalAlignment = Alignment.CenterVertically) {
            if (info.flag.isNotEmpty()) {
                Text(
                    text = info.flag,
                    color = MiuixTheme.colorScheme.onSurface,
                    style = MiuixTheme.textStyles.body1,
                )
                Spacer(modifier = Modifier.width(6.dp))
            }
            Text(
                text = info.ip.ifEmpty { "—" },
                color = MiuixTheme.colorScheme.onSurface,
                style = MiuixTheme.textStyles.body1,
            )
        }
        Spacer(modifier = Modifier.height(6.dp))
        val place = listOf(info.country, info.region, info.city)
            .filter { it.isNotEmpty() }
            .joinToString(" · ")
        if (place.isNotEmpty()) {
            Text(
                text = place,
                color = MiuixTheme.colorScheme.onSurfaceSecondary,
                style = MiuixTheme.textStyles.body2,
            )
        }
    }
}

@Composable
private fun OwnerSection(info: EgressInfo) {
    InfoSection("归属") {
        InfoRow("运营商", info.isp.ifEmpty { "—" })
        InfoRow("ASN", if (info.asn > 0) "AS${info.asn}" else "—")
        InfoRow("组织", info.organization.ifEmpty { "—" })
        InfoRow("时区", info.timezone.ifEmpty { "—" })
        InfoRow("邮编", info.postalCode.ifEmpty { "—" })
    }
}

/** ip_type 到中文的映射。 */
private fun typeLabel(ipType: String): String = when (ipType) {
    "hosting" -> "机房 IP"
    "isp" -> "运营商 IP"
    "business" -> "商业 IP"
    "mobile" -> "移动网络"
    "proxy" -> "代理 IP"
    else -> "未知"
}

@Composable
private fun TypeSection(info: EgressInfo) {
    InfoSection("IP 类型 / 纯净度") {
        InfoRow("类型", typeLabel(info.ipType))
        InfoRow("代理", if (info.isProxy) "是" else "否")
        InfoRow("机房", if (info.isHosting) "是" else "否")
        InfoRow("移动网络", if (info.isMobile) "是" else "否")
    }
}

@Composable
private fun MeasureSection(info: EgressInfo) {
    InfoSection("测量信息") {
        InfoRow("数据源", info.source.ifEmpty { "—" })
        InfoRow("耗时", "${info.latencyMs} ms")
        InfoRow("检测时间", info.checkedAt.ifEmpty { "—" })
    }
}
