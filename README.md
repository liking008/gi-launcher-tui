# GI Launcher TUI

一个用 **Go + Bubble Tea** 编写的 **原神（Genshin Impact）**（国服/国际服/B服）
终端启动器。参考
[Snap.Hutao.Remastered](https://github.com/SnapHutaoRemasteringProject/Snap.Hutao.Remastered)
与 [an-anime-game-launcher](https://github.com/an-anime-team/an-anime-game-launcher)
的实现，支持多服务器管理、增量/全量下载、断点续传、版本切换与游戏启动。

> Genshin Impact / 原神 launcher for the terminal (Linux/Arch).
>
> **关键词 / keywords**：Genshin Impact · 原神 · 米哈游 · miHoYo · launcher ·
> 启动器 · dwproton · proton · TUI · Bubble Tea · sophon · Linux · Arch

## 功能

- **多服务器**：官服 / B服 / 国际服，切换时通过重命名 `_Data` 目录 + 整理差异文件，
  共享资源只存一次（硬链接），切换零复制。
- **下载 / 更新**：基于官方 sophon 分块接口（`getBuild` → zstd/protobuf 清单 → 分块），
  支持断点续传（按文件跳过）、复用已有资源、热更新文件保留（按大小校验）。
- **增量补丁**：支持旧式 `.hdiff` 增量包（通过 `hpatchz` 应用）。
- **校验**：按 `pkg_version` 清单比对本地文件（MD5 + 大小）。
- **账号切换**：参照胡桃工具箱，把游戏 SDK 写入 wine prefix 注册表（`user.reg`）的
  `MIHOYOSDK_ADL_PROD_*` 自动登录数据保存为账号记录，选择后写回注册表，下次启动即生效。
- **用户协议**：拉取当前服务器协议。
- **游戏启动**：使用系统 `dwproton` + 独立 wine prefix，参考 aagl 的参数
  （`WINEPREFIX`、`WINE_ENABLE_TIMEOUT_FIX=1`、`PROTON_USE_WINED3D=0`、DXVK）。

## 运行环境

仅适用于 **Linux（x86_64/amd64）**，主要面向 **Arch 系发行版**。该项目使用 Linux
特有的 `syscall.SysProcAttr{Setsid}` 等 API，不适用于 Windows / ARM，也不提供
对应产物。

- **启动游戏强依赖 `dwproton`**（dawn-winery 出品的 gacha 修复版 Proton）：
  - Arch / AUR：安装 `dwproton-bin`；
  - 其他发行版：从
    [dawn.wine/dawn-winery/dwproton](https://dawn.wine/dawn-winery/dwproton/)
    下载 dwproton 并放到自己的目录（启动器通过 `$DWPROTON` 或系统路径查找）。它不能被省略，否则启动游戏功能不可用。
- 下载 / 校验 / 版本切换等其他功能不依赖 `dwproton`。

## 构建与运行

```bash
go build -o gi-launcher-tui .
./gi-launcher-tui        # 在真实终端中运行
```

依赖：Go 1.21+（发布产物为 `CGO_ENABLED=0` 的静态链接可执行文件）。

你也可以从 GitHub Releases 直接下载已构建的静态可执行文件。

## 命令行参数

```bash
gi-launcher-tui                      # 打开 TUI
gi-launcher-tui --version            # 显示版本
gi-launcher-tui --help               # 显示帮助
gi-launcher-tui --config /path/config.json
gi-launcher-tui --game-dir "/path/Genshin Impact Game" --edition oversea
gi-launcher-tui --auto-save=false
```

- `--config <path>`：配置文件路径（等价于环境变量 `GIH_LANCHER_CONFIG`）
- `--game-dir <path>`：覆盖游戏安装目录（仅本次运行）
- `--edition <key>`：覆盖服务器 `official_cn` / `bilibili` / `oversea`（仅本次运行）
- `--auto-save[=true|false]`：游戏退出时是否自动保存登录记录（默认开，也可在设置页按 `a` 切换）

## Arch Linux 安装 / 打包

仓库自带 `PKGBUILD`、`.desktop` 桌面项和 SVG 图标，可直接用 `makepkg` 构建标准 pacman 包：

```bash
git clone https://github.com/liking008/gi-launcher-tui.git
cd gi-launcher-tui
makepkg -si          # 构建并安装
```

安装后会：

- 可执行文件：`/usr/bin/gi-launcher-tui`
- 桌面项：`/usr/share/applications/gi-launcher-tui.desktop`（在应用菜单里以「原神启动器 (TUI)」出现，点击会在终端中打开）
- 图标：`/usr/share/icons/hicolor/scalable/apps/gi-launcher-tui.svg`

也可以直接用 `makepkg -s` 只生成 `gi-launcher-tui-*.pkg.tar.zst` 再手动 `pacman -U` 安装。

## 界面操作

- 主菜单：`↑/↓` 选择 · `enter` 进入 · `q` 退出（仅主页）
- 版本/服务器页：`enter` 确认切换（切换后自动整理）· `t` 整理 · `d` 下载 · `p` 协议
- 下载页：`d` 开始下载 · `t` 整理 · `r` 重新获取
- 校验页：`v` 重新校验（完整 MD5）· `d` 只下载本次校验标记的缺失/损坏文件（自动开始修复）
- 账号页：`↑/↓` 选择账号 · `enter` 应用 · `a` 保存当前账号 · `e` 改标签 · `d` 删除
- 设置页：`enter` 编辑路径 · `a` 切换自动保存登录 · `s` 保存

> 校验页做完完整 MD5 校验后，按 `d` 会带着这次的校验结果进入下载页，只下载那些缺失/大小不符/损坏的文件（不会重新扫描整个安装目录）。

## 配置

`~/.config/gi-launcher/config.json`（可用 `GIH_LANCHER_CONFIG` 覆盖路径）：
游戏目录、下载目录、版本目录、工具目录、wine prefix、语音包、并发数等。
默认下载/工具目录在 `~/.cache/gi-launcher`，备份在 `<下载目录>/backup`。

## 目录结构

```
internal/
  config/   持久化配置
  game/     游戏目录解析、服务器切换（重命名/整理/备份）、config.ini
  edition/  服务器定义（官服/B服/国际服）
  resource/ 官方 getGamePackages / getGameBranches / 协议 API
  sophon/   sophon 分块下载（zstd + 手写 protobuf 清单、分块组装、复用/跳过）
  download/ 通用断点续传下载器
  manifest/ pkg_version 解析与校验
  patch/    hdiff 增量补丁应用
  archive/  zip 解压
  account/  账号配置与 wine 注册表读写
  tui/      Bubble Tea 界面
```