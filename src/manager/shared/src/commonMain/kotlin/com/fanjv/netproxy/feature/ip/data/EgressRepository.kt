package com.fanjv.netproxy.feature.ip.data

import com.fanjv.netproxy.core.api.NetProxyApiClient
import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

/**
 * 出口 IP 与归属信息。
 *
 * 字段与 `GET /api/v1/egress/ip` 的 `data`（扁平 snake_case 对象）一一对应。
 * 每个字段都有默认值：后端 Go struct 带 `omitempty`，零值字段可能整个不出现。
 */
@Serializable
data class EgressInfo(
    val ip: String = "",
    val isp: String = "",
    val organization: String = "",
    val asn: Int = 0,
    val country: String = "",
    @SerialName("country_code") val countryCode: String = "",
    val region: String = "",
    @SerialName("region_code") val regionCode: String = "",
    val city: String = "",
    val timezone: String = "",
    @SerialName("postal_code") val postalCode: String = "",
    @SerialName("continent_code") val continentCode: String = "",
    val latitude: Double = 0.0,
    val longitude: Double = 0.0,
    @SerialName("ip_type") val ipType: String = "",
    @SerialName("is_proxy") val isProxy: Boolean = false,
    @SerialName("is_hosting") val isHosting: Boolean = false,
    @SerialName("is_mobile") val isMobile: Boolean = false,
    val flag: String = "",
    val source: String = "",
    @SerialName("latency_ms") val latencyMs: Long = 0,
    @SerialName("checked_at") val checkedAt: String = "",
)

/**
 * 出口 IP 查询仓库。
 *
 * path 不带 `/api/v1` 前缀（与 `PolicyRepository` 的 `"/catalog/groups"` 一致），
 * `read<T>` 会自动解开 `{schema,ok,code,message,data}` 信封并返回 T。
 * `force = true` 对应 `?force=1`，绕过宿主侧 10 分钟缓存。
 */
class EgressRepository(private val client: NetProxyApiClient) {

    suspend fun read(force: Boolean = false): EgressInfo =
        client.read<EgressInfo>("/egress/ip", if (force) mapOf("force" to "1") else emptyMap())
}
