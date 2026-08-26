# SeedPilot

SeedPilot 是一个去中心化的 PT 自动补种工具：扫描本地做种库，自动发现缺失的种子，并通过站点搜索与 P2P 网络匹配获取种子文件后推回下载器做种。

> **状态：公测（Beta）**。功能可用但仍处于早期阶段，配置格式与行为可能随版本调整。请勿在生产环境中无人值守运行，使用前请完整阅读本文档。

## 特性

- **本地库扫描**：监控做种目录，识别缺失/不完整的种子并自动补齐。
- **站点搜索**：支持 NexusPHP 模板站点（自定义搜索路径与下载路径模板），凭 Cookie 检索并下载种子。
- **去中心化匹配**：基于 libp2p 的 P2P 网络（gossipsub 广播 + PSI 隐私集合求交），节点间仅交换哈希映射记录，不上传 Cookie 等敏感信息；节点身份由自动创建的 `seedpilot.key` 标识。
- **下载器对接**：支持 qBittorrent 与 Transmission 的 Web API。
- **Web 管理界面**：单二进制内嵌 UI（默认端口 8900），含首次配置向导、仪表盘与设置页。
- **定时调度**：按 `schedule.interval`（默认 6 小时）周期执行补种。

## 快速开始

### 方式一：Docker Compose（推荐）

仓库根目录的 `docker-compose.yml`：

```yaml
services:
  seedpilot:
    image: ghcr.io/f1owkang/seedpilot:latest
    container_name: seedpilot
    restart: unless-stopped
    ports:
      - "8900:8900"
    volumes:
      - ./data:/data
    environment:
      - SEEDPILOT_DB=/data/seedpilot.db
```

**首次启动前必须先准备配置文件**：SeedPilot 启动时会读取 `--config` 指定的 YAML（容器内为 `/data/config.yaml`），文件不存在或缺少下载器配置时进程会直接退出。请在挂载目录中创建最小配置 `./data/config.yaml`：

```yaml
downloaders:
  - type: qbittorrent        # 或 transmission
    url: http://192.168.1.10:8080/
    username: admin
    password: your-password
web:
  listen_addr: 0.0.0.0:8900  # 容器内必须监听 0.0.0.0，否则端口映射后无法访问
```

注意两点：

- 容器内访问宿主机/局域网服务时不要写 `127.0.0.1`，请使用宿主机局域网 IP（如上例）。
- 数据库、令牌文件、节点身份文件均落在 `/data`（对应宿主机 `./data`）。

启动：

```bash
docker compose up -d
docker compose logs -f seedpilot   # 观察启动日志，获取 Web 访问令牌
```

### 方式二：二进制运行

从 [Releases](../../releases) 下载对应平台的压缩包解压，或参考下文[开发构建](#开发构建)自行编译。

在工作目录放置 `config.yaml`（最小配置同上，`listen_addr` 保持默认 `127.0.0.1:8900` 仅限本机访问）。可选地通过环境变量指定数据库位置：

```powershell
# Windows PowerShell
$env:SEEDPILOT_DB = "D:\seedpilot\seedpilot.db"   # 可选，默认为当前目录 seedpilot.db
.\seedpilot.exe serve --config config.yaml
```

```bash
# Linux / macOS
./seedpilot serve --config config.yaml
```

常用子命令：

| 命令 | 说明 |
|---|---|
| `seedpilot serve --config config.yaml` | 常驻模式：定时补种 + Web UI |
| `seedpilot run --config config.yaml` | 单次执行一轮补种后退出 |
| `seedpilot run --no-network` | 仅本地回填，跳过 P2P 匹配 |
| `seedpilot config validate --config config.yaml` | 校验配置文件 |
| `seedpilot version` | 打印版本信息 |

## 首次配置

1. 启动后浏览器打开 `http://<主机IP>:8900`。
2. 输入访问令牌登录。令牌有两个来源：
   - **启动日志**：日志行 `web ui ready ... token=...` 中直接打印；
   - **令牌文件**：数据库同目录下的 `web-token.txt`（Compose 部署即宿主机 `./data/web-token.txt`；二进制方式默认在当前目录）。
3. 在向导页面填写下载器连接信息并测试通过；如需站点检索，添加 NexusPHP 模板站点（Cookie + 路径模板）并测试通过。
4. 提交向导后配置会写回 `--config` 指定的文件，之后可在设置页调整轮询间隔等参数。

站点路径模板示例（NexusPHP 通用形态，占位符必须保留）：

```yaml
sites:
  - name: example
    base_url: https://example.org
    cookie: "uid=000; pass=xxxx"
    search_path: /torrents.php?search={title}
    download_path: /download.php?id={id}
```

也可以完全手写 `config.yaml` 后用 `seedpilot config validate` 校验，再启动服务——向导并非必需。

## 开发构建

环境要求：Go 1.26+、Node.js 22+、PowerShell 7+。

```powershell
# 一键等价验证 Dockerfile 全部构建步骤（前端构建 + Go 静态编译 + 版本注入）
pwsh scripts\verify-local.ps1

# 后端
go vet ./...
go test ./...

# 前端（构建产物输出到 internal/web/dist，随 go:embed 打进二进制）
cd web
npm ci
npm run build
```

手动编译单二进制：

```powershell
$env:CGO_ENABLED = "0"
go build -trimpath -ldflags "-s -w -X github.com/seedpilot/seedpilot/internal/version.Version=dev -X github.com/seedpilot/seedpilot/internal/version.Commit=local" -o seedpilot.exe ./cmd/seedpilot
```

Docker 镜像由 GitHub Actions 多架构构建并发布到 `ghcr.io/f1owkang/seedpilot`（amd64/arm64），推送 `v*` 标签时触发。

## 免责声明

本项目面向 PT（Private Tracker）社区用户辅助做种。使用本工具产生的一切行为（包括但不限于站点请求频率、下载/上传流量、账号安全）由使用者自行承担风险与责任，与开发者无关。请遵守所在站点规则及当地法律法规。**PT 使用风险自负。**
