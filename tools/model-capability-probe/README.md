# 模型能力探针

直接用浏览器打开 `模型能力探针.html`，填写 API 地址与密钥，读取模型并选择一个模型后运行测试。无需安装依赖。HTML 内嵌图片、音频和视频样本，原有四项能力测试与刷新保存密钥继续保留。

## Gemini 渠道检测

渠道检测单独运行，不会随四项能力测试启动。自动协议优先请求 Gemini 原生接口，失败后尝试 OpenAI 兼容接口。也可通过原有请求协议选择器指定接口。

快速模式采集响应字段，探测非法 topP 或兼容接口 seed / stop，再比较同一道小说题在默认和 BLOCK_NONE 设置下的响应。深度模式增加非法安全枚举、labels 和兼容接口 seed，必要时再尝试 OFF。兼容协议的安全参数透传取决于网关支持。

明确返回最小请求体字节限制时，可补长重试一次，最大门槛为 65536 字节。补长会改变 token 基线，报告会标注。认证头最多切换一次，每个请求最长 150 秒，整轮最长 10 分钟、最多 24 次真实请求。HTTP 错误正文最多等待 400ms，最多读取 1MiB。停止会终止在途请求，不会继续发起后续请求。

每条记录可展开请求体、原始响应、耗时和采样字段，并可导出脱敏 JSON。报告在内存中保留，切换模型、地址或协议会清空旧报告。密钥仅保存在原有本地浏览器存储中，不包含在报告里。请求直接发往目标地址，无第三方代理与统计上报，目标接口需要允许浏览器 CORS。

方法参考 GemiLens 于 2026-12-17 公开部署的前端实现，采用独立实现与重新编写的小说提示。thoughtSignature 仅匹配前缀，没有密码学验签。响应字段和错误正文均可被网关改写，工具不提供真实来源认证，不以 token 数或小说输出推断模型身份或隐藏提示词。

## 验证

纯逻辑与模拟 HTTP 检查使用 Node.js 内置测试框架，无需安装依赖。

```sh
node --test tools/model-capability-probe/channel.test.cjs
```

浏览器检查需要本机 Chrome 和 playwright-core，通过 `PROBE_PLAYWRIGHT_MODULE` 指定安装路径。测试仅使用本机模拟 HTTP，不发起真实 API 请求。

```sh
PROBE_PLAYWRIGHT_MODULE=/absolute/path/to/playwright-core node tools/model-capability-probe/browser.test.cjs
```

桌面分发副本为 `/Users/alien/Desktop/模型能力探针.html`。修改后同步此副本，保留原内嵌媒体。该工具不属于生产应用构建或部署流程。
