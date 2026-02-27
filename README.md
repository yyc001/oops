# 🐙 Oops CLI

Oops 是一个小而有趣的命令行 AI 工具，用自然语言帮你生成 shell 命令（未来版本）。  
这个初始版本（MVP）专注于 **首次运行引导用户配置 AI backend 和 API key**。

---

## 🚀 特性（初始版本）

- 跨平台：支持 **Linux / macOS / Windows (CMD / PowerShell)**  
- 简单安全：配置文件保存在用户目录下 (`~/.config/oops/config.toml` 或 `%APPDATA%\oops\config.toml`)  
- Setup wizard：首次运行时引导你选择 backend 并输入 API key  
- 准备好下一步扩展：自然语言 → 命令生成

---

## 💻 安装

**前提**：你需要安装 [Go 1.21+](https://go.dev/dl/)

```bash
# 克隆仓库
git clone https://github.com/yyc001/oops.git
cd oops

# 编译可执行文件
go build -o oops ./cmd/oops

# 直接运行（开发模式）
go run ./cmd/oops
````

> 可执行文件会生成在当前目录下，可以移动到 PATH 下方便使用。

---

## 🎯 使用方法

### 第一次运行（没有配置）

```bash
$ oops
```

你会看到：

```
Oops! Looks like this is your first time here 👋

Please choose an AI backend:
  1) OpenAI
  2) Anthropic (coming soon)
  3) Google Gemini (coming soon)

Enter choice [1-3]:
```

1. 输入数字选择 backend
2. 输入对应 API key（输入时不会回显）
3. 保存到本地配置文件

完成后，你会看到：

```
✅ Configuration saved successfully!
You are all set 🎉
Try: oops "how to find files larger than 1GB"
```

---

### 后续运行（已有配置）

```bash
$ oops
Oops is ready. (backend: openai)
```

目前只做了 setup 检查，后续版本会接入 AI backend 并生成命令。

### Shell history 意图推测（新）

Oops 支持通过 hook 记录最近 shell 执行信息（命令、输出、返回码），并在聊天时作为上下文帮助 AI 推测你的真实意图。

日志命令格式：

```bash
oops hook log -shell <shell> -cmd "<command>" -cwd "<pwd>" -exit <code> -out -
```

其中 `-out -` 表示从标准输入读取命令输出。

#### PowerShell 示例（捕获输出 + 返回码）

可直接使用仓库脚本 [hooks/powershell/oo.ps1](hooks/powershell/oo.ps1)，或把下面函数加入你的 PowerShell profile：

```powershell
function oo {
    param([Parameter(ValueFromRemainingArguments = $true)] [string[]]$Args)
    $cmd = ($Args -join ' ')
    $output = Invoke-Expression $cmd 2>&1 | Out-String
    $exitCode = if ($LASTEXITCODE -ne $null) { $LASTEXITCODE } else { 0 }

    $output
    $output | oops hook log -shell powershell -cmd $cmd -cwd $PWD.Path -exit $exitCode -out -
}
```

然后用 `oo <your command>` 执行命令，即可把结果实时写入 Oops history。

#### Bash 示例（捕获输出 + 返回码）

可直接使用仓库脚本 [hooks/bash/oo.sh](hooks/bash/oo.sh)，或把下面函数加入 `~/.bashrc`：

```bash
oo() {
  cmd="$*"
  output=$(eval "$cmd" 2>&1)
  code=$?
  printf "%s\n" "$output"
  printf "%s" "$output" | oops hook log -shell bash -cmd "$cmd" -cwd "$PWD" -exit "$code" -out -
  return $code
}
```

然后用 `oo <your command>` 执行命令来记录历史上下文。

#### 无感自动模式（推荐）

如果你希望不改命令习惯（继续直接输入普通命令），可以启用自动 hook：

- Bash: source [hooks/bash/auto_history.sh](hooks/bash/auto_history.sh)
- PowerShell: dot-source [hooks/powershell/auto_history.ps1](hooks/powershell/auto_history.ps1)

示例：

```bash
# ~/.bashrc
source /path/to/oops/hooks/bash/auto_history.sh
```

```powershell
# $PROFILE
. E:\path\to\oops\hooks\powershell\auto_history.ps1
```

说明：

- 自动模式会记录：命令、当前目录、退出码。
- 自动模式默认不捕获完整输出（为了更低开销与更高稳定性）。
- 如果你需要“输出也记录”，请使用 `oo` 包装函数模式。

---

## ⚙️ 配置文件位置

| 平台            | 配置文件路径                       |
| ------------- | ---------------------------- |
| Linux / macOS | `~/.config/oops/config.toml` |
| Windows       | `%APPDATA%\oops\config.toml` |

> 文件权限：仅限当前用户可读写

示例内容：

```toml
backend = "openai"

[openai]
api_key = "sk-xxxx"
model = "gpt-4o-mini"
```

---

## 🧩 未来计划

* 📝 支持更多 AI backend（Anthropic / Google Gemini / Azure OpenAI）
* 🔎 根据自然语言生成 shell 命令
* 📚 保存和分析 shell history
* 🔐 更安全的 API key 管理（Keychain / Credential Manager）
* ⚡ CLI 子命令体系 (`oops config`, `oops doctor`, `oops run`)

---

## 📝 注意事项

* 当前版本仅用于配置 backend 和 API key
* API key **不会被打印或存储在 shell history**
* Windows 上 NTFS 权限可能不完全等同 Linux 600 模式，但文件只在当前用户下可读写

---

## ❤️ 贡献

欢迎 fork & PR！

* 功能建议：增加 backend、命令生成
* Bug 修复：跨平台行为、权限处理
* UX 改进：交互、输出美化

---

## 📜 License

MIT License

