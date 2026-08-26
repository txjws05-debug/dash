# mem —— Local AI Memory Engine

mem 是一个本地 AI 长期记忆引擎。

将你的文件自动转换为结构化事实,通过 CLI 和 MCP Server 提供给 Claude Code、DeepSeek Harness 等 AI Agent 使用。默认走 **OpenAI 兼容 API(开箱即用 DeepSeek)**,不再依赖 Anthropic。

## DeepSeek Harness 插件

[`dsh-memory-bundle/`](./dsh-memory-bundle) 是本项目的 DeepSeek Harness
(DSH)原生插件:自包含 bundle,内置 SQLite 存储,提供 `memory_search` /
`memory_remember` / `memory_context` 三个工具,完全不依赖 LLM API。安装:

```sh
dsh plugin --profile <name> add dsh-memory-bundle
```

发布步骤见 [`dsh-memory-bundle/PUBLISHING.md`](./dsh-memory-bundle/PUBLISHING.md)。

## 安装

```bash
git clone https://github.com/Paloma966/dsh-mem.git
cd dsh-mem
go build -o mem ./cmd/mem
mv mem ~/.local/bin/  # 或任何在 PATH 中的位置
```

Windows PowerShell:

```powershell
git clone https://github.com/Paloma966/dsh-mem.git
cd dsh-mem
go build -o mem.exe .\cmd\mem
```

## 快速开始

### 1. 初始化

```bash
mem init
```

创建 `~/.mem/`,包含 SQLite 数据库和默认配置。

> **Windows 用户注意**:`mem init` 依赖 `HOME` 环境变量。PowerShell 默认没有这个变量,会导致 `cannot determine home directory` 错误。两种修法任选其一:
>
> ```powershell
> # 临时(只对当前 PowerShell 会话)
> $env:HOME = $env:USERPROFILE
>
> # 永久(写用户环境变量,重开 PowerShell 后生效)
> [Environment]::SetEnvironmentVariable("HOME", $env:USERPROFILE, "User")
> ```
>
> 或者用 `--db` 和 `--config` flag 显式指定路径绕过:
>
> ```powershell
> .\mem.exe --db "$env:USERPROFILE\.mem\memory.db" init
> ```

### 2. 设置 API Key

mem 走 OpenAI 兼容协议,默认指向 DeepSeek。任意 OpenAI 兼容厂商均可(见下表)。

```bash
export OPENAI_API_KEY="sk-your-deepseek-key"
# 可选:换其他厂商或模型时才设这两个
export OPENAI_BASE_URL="https://api.deepseek.com/v1"  # 默认即此值
export OPENAI_MODEL="deepseek-chat"                   # 默认即此值
```

PowerShell:

```powershell
$env:OPENAI_API_KEY = "sk-your-deepseek-key"
# 永久(可选)
[Environment]::SetEnvironmentVariable("OPENAI_API_KEY", "sk-your-deepseek-key", "User")
```

可选的 OpenAI 兼容厂商:

| 厂商 | `OPENAI_BASE_URL` | `OPENAI_MODEL` |
|------|-------------------|----------------|
| DeepSeek(默认) | `https://api.deepseek.com/v1` | `deepseek-chat` |
| 智谱 | `https://open.bigmodel.cn/api/paas/v4` | `glm-4-flash` |
| Moonshot | `https://api.moonshot.cn/v1` | `moonshot-v1-8k` |
| 通义千问 | `https://dashscope.aliyuncs.com/compatible-mode/v1` | `qwen-turbo` |
| 本地 Ollama | `http://localhost:11434/v1` | `qwen2.5:7b` 等本地模型名 |

> DeepSeek 价格参考:输入 ¥0.5/百万 token、输出 ¥1/百万 token。导入一份几 KB 的文档大约几厘钱,5 元额度够导入数千份文档。
>
> DeepSeek key 申请:https://platform.deepseek.com → API Keys → 创建。
>
> 注意:`deepseek-reasoner` 会忽略 `response_format` 参数,抽事实请用 `deepseek-chat`。

### 3. 导入文件

```bash
echo '# 项目 Alpha

## 技术栈
- 语言: Go
- 数据库: SQLite
- 负责人: 张三

## 里程碑
- 2026-08-01 上线' > /tmp/design.md

mem import /tmp/design.md -y
```

输出:

```
解析: /tmp/design.md (markdown, 0.1KB, 9行)
抽取中...

识别到的事实:

  [design]
    project.language                  = Go            [置信度: 0.95]
    project.database                  = SQLite        [置信度: 0.95]
    project.owner                     = 张三           [置信度: 0.94]
    project.deadline                  = 2026-08-01    [置信度: 0.91]

✓ 保存 4 条, 跳过 0 条 (未变化)
```

### 4. 查询

```bash
# 查看某个命名空间
mem show alpha.*

# 搜索
mem find Go

# 查看来源
mem source alpha.project.owner
```

### 5. Claude Code 集成

在 `~/.claude/settings.json` 中添加:

```json
{
  "mcpServers": {
    "mem": {
      "command": "mem",
      "args": ["serve"]
    }
  }
}
```

重启 Claude Code 后,就可以在对话中使用 MCP 工具:

- `memory_search` — 搜索记忆
- `memory_context` — 获取命名空间上下文
- `memory_remember` — 手动添加记忆

> MCP server 本身只读写本地 SQLite,**不需要任何 API key**。LLM 调用只在 `mem import` 抽事实时发生。

## 命令参考

| 命令 | 说明 |
|------|------|
| `mem init` | 初始化 ~/.mem |
| `mem import <file> [-y] [--ns name]` | 导入文件,AI 抽取事实 |
| `mem show <pattern>` | 按 key 模式查看 |
| `mem find <keyword> [--ns name]` | 关键词搜索 |
| `mem query <keywords>` | 增强搜索 |
| `mem source <key>` | 查看来源和历史 |
| `mem list [namespace]` | 列出命名空间或 keys |
| `mem serve` | 启动 MCP stdio server |

可选 flag:

| flag | 说明 |
|------|------|
| `--config <path>` | 指定配置文件(默认 `~/.mem/config.yaml`) |
| `--db <path>` | 指定数据库路径(默认 `~/.mem/memory.db`) |
| `-m, --model <name>` | 单次覆盖模型名(默认读 `OPENAI_MODEL`) |
| `-y, --yes` | 跳过保存确认 |
| `--ns <name>` | 强制命名空间(默认从文件名推断) |

## 架构

```
文件 (MD/TXT/...) → Parser → Extractor (OpenAI 兼容 API) → Memory Core (SQLite)
                                                                │
                                                ┌───────────────┴───────────────┐
                                                │                               │
                                             CLI                          MCP Server
                                         (mem import/show/...)            (stdio, Claude Code)
```

`Extractor` 是接口,目前实现两种:

| 实现 | 文件 | 说明 |
|------|------|------|
| `ClaudeExtractor` | [`internal/extractor/claude.go`](./internal/extractor/claude.go) | 走 Anthropic Messages API + tool_use 协议,需 `ANTHROPIC_API_KEY` |
| `OpenAIExtractor` | [`internal/extractor/openai.go`](./internal/extractor/openai.go) | 走 OpenAI 兼容 `/chat/completions`,用 `response_format: json_object` 让模型直接吐 JSON,默认 DeepSeek |

CLI 当前默认用 `OpenAIExtractor`。如要切回 Claude,改 [`internal/cli/import.go`](./internal/cli/import.go) 中的 `NewOpenAIExtractor` 调用为 `NewClaudeExtractor` 即可。

## Key 格式

三段式:`namespace.entity.attribute`

```
alpha.project.language  = Go
alpha.project.owner     = 张三
preference.editor       = vim
```

## 配置

`~/.mem/config.yaml`(`mem init` 自动生成):

```yaml
llm:
  provider: openai
  base_url: ${OPENAI_BASE_URL}   # 留空走默认 https://api.deepseek.com/v1
  model: ${OPENAI_MODEL}          # 留空走默认 deepseek-chat
  api_key: ${OPENAI_API_KEY}

import:
  default_confidence: 0.80
  auto_save: false

mcp:
  transport: stdio
```

## 技术栈

- Go 1.26+
- SQLite (modernc.org/sqlite, 纯 Go, 无 CGO)
- OpenAI 兼容 API(默认 DeepSeek,可换智谱/Moonshot/Qwen/Ollama 等)
- cobra + viper (CLI)
- MCP JSON-RPC 2.0 over stdio
- DSH 插件:`node:sqlite` + Cordis

## License

MIT
