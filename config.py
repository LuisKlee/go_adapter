"""Go Adapter 插件配置定义。"""

from __future__ import annotations

from typing import ClassVar

from src.core.components.base.config import BaseConfig, Field, SectionBase, config_section


class GoAdapterConfig(BaseConfig):
    """Go Adapter 配置。"""

    config_name: ClassVar[str] = "config"
    config_description: ClassVar[str] = "Go Bridge 适配器配置"

    @config_section("plugin", title="插件设置", tag="plugin", order=0)
    class PluginSection(SectionBase):
        """插件开关与版本信息。"""

        enabled: bool = Field(
            default=True,
            description="是否启用 Go 适配器",
            label="启用适配器",
            tag="plugin",
            order=0,
        )
        config_version: str = Field(
            default="0.1.0",
            description="配置文件版本",
            label="配置版本",
            disabled=True,
            tag="plugin",
            order=1,
        )

    @config_section("bridge", title="Go Bridge", tag="network", order=10)
    class BridgeSection(SectionBase):
        """Go 桥接服务连接配置。"""

        base_url: str = Field(
            default="http://127.0.0.1:18084",
            description="Go Bridge 服务地址",
            label="Bridge 地址",
            placeholder="http://127.0.0.1:18084",
            tag="network",
            order=0,
        )
        token: str = Field(
            default="",
            description="可选认证令牌（为空表示不鉴权）",
            label="Bridge Token",
            input_type="password",
            placeholder="可选",
            tag="security",
            order=1,
        )
        poll_interval_seconds: float = Field(
            default=1.0,
            description="轮询 Go Bridge 拉取消息的间隔（秒）",
            label="轮询间隔",
            ge=0.1,
            le=30.0,
            step=0.1,
            input_type="slider",
            tag="network",
            order=2,
        )
        request_timeout_seconds: float = Field(
            default=10.0,
            description="HTTP 请求超时时间（秒）",
            label="请求超时",
            ge=1.0,
            le=120.0,
            step=1.0,
            input_type="slider",
            tag="network",
            order=3,
        )

    @config_section("bot", title="Bot 信息", tag="user", order=20)
    class BotSection(SectionBase):
        """默认 Bot 信息（Bridge 不可用时回退）。"""

        bot_id: str = Field(
            default="go-bot",
            description="Bot ID",
            label="Bot ID",
            tag="user",
            order=0,
        )
        bot_name: str = Field(
            default="Go Bridge Bot",
            description="Bot 名称",
            label="Bot 名称",
            tag="user",
            order=1,
        )
        platform: str = Field(
            default="go",
            description="平台标识",
            label="平台",
            tag="user",
            order=2,
        )

    plugin: PluginSection = Field(default_factory=PluginSection)
    bridge: BridgeSection = Field(default_factory=BridgeSection)
    bot: BotSection = Field(default_factory=BotSection)
