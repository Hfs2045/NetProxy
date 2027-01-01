在官方 v9.2.7 模块包基础上新增：

## 1. 底栏第 5 个标签页「IP」

- 出口 IP（双源竞速 api.ip.sb / ipwho.is，走本地 mixed 入站，失败回退直连）
- 归属（运营商 / ASN / 组织 / 时区 / 邮编）
- IP 类型 / 纯净度（代理 / 机房 / 移动网络）
- 测量信息（数据源 / 耗时 / 检测时间）

## 2. 代理页节点列表加国家国旗

- 每个节点卡片标题前显示 emoji 国旗
- 节点服务器地址取自 Catalog 的 provider.json，按 IP 查归属国家
- 双源竞速查询（ipwho.is / ipapi.co），单源失败自动切换
- 订阅里被写成公司名或街道地址的无效 server 会跳过，不会误标国家
- 后端按服务器地址缓存 24 小时，失败静默重试，不影响主功能

## 3. 节点带宽测速改为并发

之前是「临时切 selector → 下载大文件 → 切回」的串行方案，20 个节点要两分钟。
现在改用 sing-box 内核原生的 `StartNetworkQualityTest` RPC：

- `outboundTag` 直接绑定出站，**不经过策略组**，所以每个节点可以真正同时测
- 默认 6 路并发（上限 10），单节点测速 8 秒
- 20 个节点约 20 秒出结果，比之前快 5 倍以上
- 测速源改用内核自带的 Apple mensura CDN（`mensura.cdn-apple.com`），不用公共大文件站，不再出现 403
- 测速值显示在节点卡片右侧，按速度变色（≥50 Mbps 绿，≥10 橙，否则红）

## 接口

- `POST /api/v1/proxy/speedtest`
  body `{core_started_at_millis, group_tag, members[], max_concurrent?, max_runtime_seconds?}`
- 返回 `{outbound, mbps, latency_ms, elapsed_ms, error?}[]`
- `GET /api/v1/nodes/flags` 返回各节点的国家与旗帜

## 注意

APK 使用自签名证书（fork 无法复用上游固定密钥），与官方版签名不同。
刷入前请先在 Magisk 里卸载/禁用官方 NetProxy 模块，或先卸载官方管理器应用，
否则 `pm install -r` 会因签名不一致失败。

模块内容：NetProxy.apk / bin/netproxyd / bin/android-platform.dex 三个文件被替换，
bin/sing-box、webroot、defaults 沿用官方 v9.2.7 产物。
