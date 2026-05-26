# Go Adapter 插件

这是一个独立目录的 Neo-MoFox 适配器插件，用于把 Go 服务接入现有插件系统。

## 目录结构

- plugin.py：Python 侧 Adapter（继承 BaseAdapter）
- config.py：插件配置定义
- manifest.json：插件声明
- go_bridge/：Go 侧桥接服务示例

## 工作方式

1. Go 服务通过 POST /ingest 写入平台事件。
2. Python Adapter 定时调用 GET /poll 拉取事件，转换为 MessageEnvelope 推给 Core。
3. Core 下发消息后，Adapter 调用 POST /send 转发给 Go 服务。

## 使用步骤

1. 启动 Go 示例服务：

```bash
cd plugins/multilingual_adapters/go_adapter/go_bridge
go run .
```

2. 启动 Neo-MoFox：

```bash
uv run main.py
```

3. 调整配置文件：

- config/plugins/go_adapter/config.toml
- bridge.base_url 默认是 http://127.0.0.1:18084

4. 模拟上行事件：

```bash
curl -X POST http://127.0.0.1:18084/ingest \
  -H "Content-Type: application/json" \
  -d "{\"messageId\":\"m-1\",\"userId\":\"u-1\",\"text\":\"hello from go\"}"
```

## 开发文档

- 详见《MOD使用与开发指南》：plugins/multilingual_adapters/go_adapter/MOD使用与开发指南.md
