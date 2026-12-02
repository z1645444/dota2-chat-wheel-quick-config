# Dota 2 Chat Wheel Quick Config

轻量跨平台（Windows / macOS / Linux）Dota 2 聊天轮盘配置工具，内置 87 条全账号通用免费短语与推荐布局，可直接修改本地游戏配置。

当前版本：`v0.1.0` | [下载 Releases](https://github.com/z1645444/dota2-chat-wheel-quick-config/releases)

## 怎么使用

1. **退出 Dota 2**（游戏运行中修改会被退出时覆盖）。
2. 打开工具，自动识别 Steam 账号；若未自动找到，点击「选择 Steam 文件夹」。
3. 在左侧点击轮盘方向，在右侧点选短语（也可直接载入「推荐方案」），点击右上角「应用更改」写入。

> 如需在游戏运行时立刻生效，可点击底部的「控制台 / cfg」复制单行命令粘贴到游戏控制台，或保存为 `.cfg` 后在控制台执行 `exec chatwheel_apply`。

## 下载与平台说明

| 平台 | 文件 | 说明 |
| :--- | :--- | :--- |
| Windows 10+ | `*-windows-amd64.exe` | 单文件绿色版，双击即用 |
| macOS | `*-macos-arm64.zip` / `macos-amd64.zip` | 解压后运行；若系统拦截，在终端执行一次：<br>`xattr -cr /Applications/dota2-chat-wheel-quick-config.app` |
| Linux | `*-linux-amd64` | 需系统已安装 `libwebkit2gtk-4.1` |

## 注意事项

- **Steam Cloud 冲突**：写入后首次启动游戏若弹出云同步冲突，请选择**使用本地文件**。
- **自动备份**：每次写入前会自动备份原配置（最多保留 10 份），可在「备份」中随时恢复。
- **账号安全**：纯离线本地文件编辑，不读取内存、不注入进程、无任何网络遥测。

<details>
<summary>本地构建与发版（开发者）</summary>

依赖 Go 1.24+、Node.js 22+、pnpm 10+ 与 Wails CLI v2.17.1（Linux 另需 `libgtk-3-dev`、`libwebkit2gtk-4.1-dev`）。

```bash
go test -race -count=1 ./...
wails dev
wails build -clean -ldflags "-s -w"                 # macOS / Windows
wails build -clean -tags webkit2_41 -ldflags "-s -w" # Linux
```

发版时同步更新 `wails.json`（`info.productVersion`）与 `app.go`（`appVersion`），然后推送 `v*` tag：

```bash
git tag v0.1.0 && git push origin main v0.1.0
```

</details>
