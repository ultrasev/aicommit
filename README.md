# aicommit

AI 驱动的 Git 提交信息生成器（Go + Cobra）。

读取当前仓库已暂存（staged）的变更，生成 5 条符合 Conventional Commits 规范的候选提交信息，支持交互选择、手动编辑或直接提交。

<img src="https://github.com/ultrasev/aicommit/assets/51262739/601afec0-b0cb-4ab7-b36a-cb274247169c" width="789px">

## 安装

方式一：通过 `go install`（Go 会把二进制安装到 `$GOPATH/bin` 或 `~/go/bin`）：

```bash
go install github.com/ultrasev/aicommit@latest
```

方式二：克隆仓库后用 Makefile 安装：

```bash
git clone https://github.com/ultrasev/aicommit.git
cd aicommit

# 默认安装到 ~/.local/bin（无需 sudo，确保它在 PATH 中）
make install

# 或指定安装目录
make install PREFIX=/usr/local
```

## 配置

基本配置为 `OPENAI_BASE_URL`、`OPENAI_MODEL`、`OPENAI_API_KEY`，另可选 `COMMIT_LANGUAGE` 指定提交信息语言（默认 `en` 英文，可设为 `zh`/`cn` 中文或其他语言）。

配置统一存放在 **`~/.config/aicommit/.env`**（遵循 `XDG_CONFIG_HOME`），权限为 `0600`。

### 交互式初始化（推荐）

```bash
aicommit config init
```

按提示输入 Base URL、模型和 API Key 即可。

### 手动创建 `.env`

复制仓库中的 [`env.example`](./env.example) 到 `~/.config/aicommit/.env` 后修改：

```bash
mkdir -p ~/.config/aicommit
cp env.example ~/.config/aicommit/.env
chmod 600 ~/.config/aicommit/.env
```

内容示例（以 OpenRouter 的 DeepSeek V4.1 Flash 为例）：

```dotenv
OPENAI_BASE_URL=https://openrouter.ai/api/v1
OPENAI_MODEL=deepseek/deepseek-v4.1-flash-1214
OPENAI_API_KEY=sk-or-your-key
COMMIT_LANGUAGE=en
```

> `OPENAI_BASE_URL` 填到 `/v1`（或服务商给的基础前缀）即可，程序会自动拼接 `/chat/completions`。

### 项目 `.env` 与环境变量

也支持直接在 shell 里 `export` 这三个变量，或在当前项目目录放一个 `.env` 文件。

**优先级（高 → 低）：**
命令行参数（`--base-url` / `--model` / `--api-key` / `--language`） > 当前 shell 环境变量 > 项目目录 `.env` > `~/.config/aicommit/.env` > 默认值（`https://api.openai.com/v1` / `gpt-4o-mini`）。

查看生效配置：

```bash
aicommit config show   # API Key 打码显示
aicommit config path   # 打印全局 .env 路径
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
aicommit --dry-run               # 只打印候选信息，不执行 git commit
aicommit -y                      # 跳过确认，直接用第 1 条候选提交
aicommit --model deepseek-chat   # 临时指定模型
aicommit --language zh           # 本次生成中文提交信息
aicommit --language zh           # 本次生成中文提交信息
aicommit --version               # 查看版本
```

## 备注

- 接口协议仅支持 OpenAI 兼容的 `/chat/completions` 接口（OpenAI、DeepSeek、OpenRouter、SiliconFlow、Ollama 等均可接入）。
