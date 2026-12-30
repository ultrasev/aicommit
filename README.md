# aicommit

AI 驱动的 Git 提交信息生成器（Go + Cobra）。

<img src="https://github.com/ultrasev/aicommit/assets/51262739/601afec0-b0cb-4ab7-b36a-cb274247169c" width="789px">

读取当前仓库已暂存（staged）的变更，生成 5 条符合 Conventional Commits 规范的候选提交信息，支持交互选择、手动编辑或直接提交。

## 安装

```bash
go install github.com/ultrasev/aicommit@latest
# 或本地构建
make build && sudo make install
```

## 配置方式（推荐）

配置统一放在 XDG 配置目录 `~/.config/aicommit/` 下（若设置了 `XDG_CONFIG_HOME` 则跟随它），与 `gh`、`lazygit` 等现代 CLI 一致：

```text
~/.config/aicommit/
├── config.toml   # 非敏感设置：provider、model、base_url（权限 0644）
└── .env          # API 密钥：GEMINI_API_KEY / OPENAI_API_KEY / ANTHROPIC_API_KEY（权限 0600）
```

### 1. 交互式初始化（推荐）

```bash
aicommit config init
```

按提示选择 `gemini`（默认）/ `openai` / `anthropic`、模型、自定义 `base_url` 和 API Key，工具会自动写入上述两个文件并设置好密钥文件权限。

### 2. 直接编辑文件

`~/.config/aicommit/config.toml`：

```toml
provider = "gemini"
model = "gemini-2.5-flash"
# base_url = "..."  # 可选，使用自建网关或代理时填写
```

`~/.config/aicommit/.env`（仓库根目录也提供了模板文件 [`env.example`](./env.example)，可复制后修改）：

```dotenv
GEMINI_API_KEY=your-key-here
# 如果用 OpenAI 或 Anthropic，改为：
# OPENAI_API_KEY=sk-...
# ANTHROPIC_API_KEY=sk-ant-...
```

### 3. 环境变量 / 项目 `.env`（可选覆盖）

如果直接在 shell 里 export 了标准环境变量（`GEMINI_API_KEY`、`OPENAI_API_KEY`、`ANTHROPIC_API_KEY`），或者在当前项目目录放了 `.env`，同样会被读取。

**配置优先级（高 → 低）：**

1. 命令行参数：`--provider`、`--model`、`--base-url`
2. 当前 shell 环境变量（以及 `AICOMMIT_PROVIDER` / `AICOMMIT_MODEL` / `AICOMMIT_BASE_URL`）
3. 当前项目目录下的 `.env`
4. `~/.config/aicommit/.env`
5. `~/.config/aicommit/config.toml`
6. 内置默认值（默认 provider 为 `gemini`，默认模型 `gemini-2.5-flash`）

如果未写 `config.toml` 但 shell 中已有 `GEMINI_API_KEY` / `OPENAI_API_KEY` / `ANTHROPIC_API_KEY`，会自动推断对应的 provider。

### 支持的 Provider

| `provider` | 接口协议 | 默认模型 | 读取的环境变量名 |
| --- | --- | --- | --- |
| `gemini`（默认） | Google Gemini 原生 API | `gemini-2.5-flash` | `GEMINI_API_KEY`（或 `GOOGLE_API_KEY`） |
| `openai` | OpenAI 兼容 `/chat/completions` | `gpt-4o-mini` | `OPENAI_API_KEY` |
| `anthropic` | Anthropic `/messages` | `claude-sonnet-4-5` | `ANTHROPIC_API_KEY` |

通过设置 `base_url` + `provider = "openai"`，也可以接入 DeepSeek、OpenRouter、Ollama 等任何 OpenAI 兼容服务（自定义第三方提供商的 key 可放在 `AICOMMIT_API_KEY` 环境变量中）。

### 查看配置

```bash
aicommit config show   # 打印生效的配置（API Key 自动打码）
aicommit config path   # 打印配置目录和文件路径
```

## 使用方法

```bash
git add .
aicommit
```

- 输入 `1`–`5` 回车：使用对应候选信息执行 `git commit`
- 输入 `e`：手动输入自定义提交信息
- 输入 `0` 或 `q`：取消提交

常用参数：

```bash
aicommit --dry-run              # 只打印候选信息，不执行 git commit
aicommit -y                     # 跳过确认，直接用第 1 条候选提交
aicommit --model gemini-2.5-pro # 临时指定模型
aicommit --version              # 查看版本
```
