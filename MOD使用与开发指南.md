# Go Adapter MOD 使用与开发指南

本文档面向开发者，说明如何在 Neo-MoFox 中使用和开发 Go Adapter 的 mod（模块化扩展能力）。

## 1. 适用范围

本指南覆盖以下内容：

- 如何启动并验证现有 Go Adapter mod
- 如何新增一个 mod 能力并接入消息链路
- 开发时的接口契约与目录约定
- 常见问题与排查方法

## 2. 术语说明

在本目录中，mod 指围绕 Go 侧桥接能力的模块化扩展逻辑。通常包括：

- Go 侧事件生产或平台对接逻辑
- Python 侧事件转换和消息下发逻辑
- 可选的协议映射和业务规则

## 3. 目录与职责

目录位置：plugins/multilingual_adapters/go_adapter

- plugin.py：Python 侧适配器主入口，负责上下行消息桥接
- config.py：配置定义
- manifest.json：插件元信息与组件声明
- go_bridge：Go 示例服务

建议新增 mod 时保持同样分层：

- Go 侧专注平台协议接入和事件采集
- Python 侧专注 MessageEnvelope 映射与 Core 对接

## 4. 快速使用

### 4.1 启动 Go Bridge

在仓库根目录执行：

```bash
cd plugins/multilingual_adapters/go_adapter/go_bridge
go run .
```

默认监听端口为 18084。

### 4.2 启动 Neo-MoFox

在仓库根目录执行：

```bash
uv run main.py
```

### 4.3 配置检查

配置文件路径：config/plugins/go_adapter/config.toml

重点字段：

- bridge.base_url：Go Bridge 地址，默认 http://127.0.0.1:18084
- bridge.poll_interval_seconds：轮询间隔
- bridge.request_timeout_seconds：请求超时
- bridge.token：可选鉴权 token

### 4.4 发送测试事件

```bash
curl -X POST http://127.0.0.1:18084/ingest \
  -H "Content-Type: application/json" \
  -d "{\"messageId\":\"m-1\",\"userId\":\"u-1\",\"text\":\"hello from go\"}"
```

如果链路正常，Python 侧会轮询获取该事件并转换为上行消息。

## 5. 当前接口契约

### 5.1 Go Bridge HTTP 接口

- GET /health：健康检查
- GET /bot-info：获取 bot 基本信息
- POST /ingest：写入平台事件队列
- GET /poll：批量拉取事件
- POST /send：接收 Python 侧下行消息

### 5.2 平台事件最小字段

建议至少包含：

- messageId：消息 ID
- userId：用户 ID
- text：文本内容

可选字段：

- groupId
- nickname
- groupName
- timestamp

### 5.3 Python 侧消息映射入口

- 上行映射：GoBridgeAdapter.from_platform_message
- 下行映射：GoBridgeAdapter._send_platform_message

新增 mod 时优先在以上两个方法扩展映射逻辑，保持桥接层职责清晰。

## 6. 如何开发一个新 mod

以下以新增 image_message_mod 为例。

### 第一步：明确协议输入输出

定义 Go 侧事件格式和 Python 侧目标消息段格式，例如：

- Go 事件 type=image，payload.url=...
- Python 映射为 message_segment 的 image 类型

### 第二步：扩展 Go 侧事件生产

在 go_bridge 中新增对应平台事件采集和规范化输出，统一写入 /ingest 队列。

要求：

- 不直接耦合 Python 细节
- 保持字段稳定、命名统一

### 第三步：扩展 Python 上行转换

在 plugin.py 的 from_platform_message 中新增分支：

- 识别新事件类型
- 生成标准 message_info 与 message_segment
- 保留 raw_message 便于追踪

### 第四步：扩展 Python 下行转换

在 _send_platform_message 中增加新消息段的回写逻辑：

- 从 MessageEnvelope 提取结构化内容
- 发送到 Go Bridge /send
- Go 侧再路由到真实平台 API

### 第五步：验证

建议至少验证以下场景：

- 私聊/群聊目标定位是否正确
- 空消息或未知类型是否被安全降级
- Go Bridge 不可用时是否有可读日志
- 超时和错误响应是否可追踪

## 7. 开发约束与建议

- 遵循三层架构，避免将业务决策塞到 Adapter
- 不滥用 fallback，优先修复根因
- 异步任务统一通过 task_manager 管理
- 保持最小日志原则，避免输出敏感信息

## 8. 常见问题排查

### 问题 1：看不到上行消息

排查顺序：

1. Go 服务是否启动，health 是否返回 ok
2. bridge.base_url 是否配置正确
3. /ingest 是否成功入队
4. /poll 是否能拉到 events
5. Python 日志是否出现轮询失败或解析失败

### 问题 2：下行消息未发送到平台

排查顺序：

1. _send_platform_message 是否被触发
2. /send 是否收到请求
3. Go 侧是否实现了真实平台下发逻辑
4. 目标 userId 或 groupId 是否正确

### 问题 3：配置修改未生效

排查顺序：

1. 是否修改了正确路径下的 config.toml
2. 配置字段名是否与 config.py 定义一致
3. 是否重启了相关服务

## 9. 推荐迭代路线

- 第 1 步：文本消息全链路稳定
- 第 2 步：图片/语音等多模态消息
- 第 3 步：平台鉴权、签名校验、重试策略
- 第 4 步：统一错误码与可观测性指标

完成以上后，再考虑将 Go Bridge 抽象为可复用 SDK 或独立服务。
