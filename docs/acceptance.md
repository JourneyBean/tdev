# 开发验收记录

最近验证：2026-12-07。源码基础版本：0.11.0。

本记录汇总第一版核心功能的自动化验证、环境实测和待验证项。

## v0.11.0 发布候选验收（2026-12-07）

Linux amd64、Go 1.27.3、OpenSSH 10.2 与 tmux 3.6 环境按 CI 参数执行
`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...`，全量通过。
CLI 用时 281.661 秒，真实 tmux 测试用时 14.827 秒。独立模式、失败转发重试、
文件完整性和双向速率的专项结果见本页。`make check`、`go mod verify` 及
Linux/macOS 的 amd64、arm64 四平台交叉构建均通过。

在隔离目录使用临时 Ed25519 密钥演练 `make release VERSION=0.11.0`，核对全部
14 个附件、两份签名、manifest 与 SHA256SUMS 所列摘要，以及四个压缩包与对应
独立二进制的逐字节一致性。安装脚本使用内置的演练公钥在临时目录完成 Linux
amd64 离线安装，程序报告 0.11.0，`traffic --help` 包含 `--watch`。
源码内置正式公钥与仓库公钥一致。正式签名、公开下载和在线安装由发布流水线验证。

候选文件与文件名经过凭据、内部标识及私人路径扫描。两处路径命中均为既有的
通用测试样例。四平台产物的构建信息与目标平台一致，未检出本机工作区或临时
构建路径。macOS 和 Linux arm64 的覆盖为交叉构建与包内容检查。

## AI skill 触发范围（2026-11-20）

Skill 格式校验通过。用临时构建执行 `skill install --agent codex`，已安装副本与源码及
SHA-256 标记一致。实际 agent 会话中的自动触发仍待验证。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 420s ./...` 和 `make check`
通过。隔离 OpenSSH、PTY 和 skill 安装集成包含在 CLI 套件中（249.876 秒）。真实 tmux
测试用时 16.345 秒，使用私有 socket 和 `/dev/null` 配置，覆盖会话归属、分屏和服务退出。

## v0.10.0 发布验收（2026-11-20）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 420s ./...` 通过。CLI 用时
239.378 秒，覆盖真实 OpenSSH 与 PTY、远端 Web 路由和工作项列表。真实 tmux 3.6
测试用时 13.846 秒，使用私有 socket 和 `/dev/null` 配置，覆盖会话归属、分屏和
服务退出。原生环境为 Linux amd64。macOS 覆盖交叉构建，浏览器证书信任与 DNS 解析
保留为客户端验收。

`make check` 通过，包含 `go vet ./...`、`gofmt -l cmd internal` 和
`git diff --check`。`make cross` 通过 Linux 和 macOS 的 amd64、arm64 构建，
四个产物的 Go 构建信息均与对应平台一致。

## 内置 AI skill 精简（2026-11-19）

对照当前构建的逐级 `--help`，核对列表范围、编辑参数、工作区功能选择和 API 入口。
Skill 格式校验通过，临时构建的 `--json skill show` 内容与源码和 SHA-256 标记一致。
Linux 隔离 OpenSSH 和真实 tmux 集成通过，覆盖跨服务器的工作项和会话查询；
Skill 安装测试覆盖暂存目录安装、人工编辑冲突和终端的逐项授权。
`go test -race ./...` 通过（CLI 230.432 秒），`go vet ./...`、gofmt 和 `git diff --check` 通过。
这些验证覆盖 CLI 和分发，模型的自动发现与触发仍需在实际 agent 会话中验收。

## 工作项概览 `ls --all`（2026-11-18）

Linux 的真实 OpenSSH 和私有 tmux 集成测试 `TestListProjectsAcrossServers` 通过。
JSON 核对默认活跃视图、`--all` 与 `--include-inactive` 的未启动项，以及 `session ls --all`
的服务器筛选行为。文本核对 `ls --all --server` 只展示指定服务器的未启动项目。
测试使用本机及两个远端配置，覆盖空远端和未托管会话；验收范围为 Linux。
`TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 420s ./...` 通过，CLI 用时 230.191 秒。
真实 tmux 测试独立重跑通过（13.219 秒），`make check` 通过。

补充验收使用仅含 `ssh` 的客户端 PATH。`ls` 在空配置和已配置项目的场景下均返回 0。
`ls --all` 显示本地未启动项目，默认视图省略该项目。远端使用真实 OpenSSH 和 tmux，
两种视图均保留运行中的远端项目。远端配置损坏时仍返回 9 并保留缓存。
补充验收后全量竞态测试通过，CLI 用时 227.633 秒。

## SSH 密码认证与连接复用（2026-11-18）

在隔离 Linux 容器中使用真实 OpenSSH、PTY 和私有 tmux socket。服务端只允许密码认证并启用 SFTP。
首次 setup 从本地签名发布包安装远端二进制，整个流程一次密码提示、一次 SSH 登录。
清除连接后，项目列表显示 unauthorized。一次 open 登录同时验证本地和远端 TCP 转发及 Web 的实际响应，已认证连接上的列表刷新成功。
分离终端后 Web 保持运行。主动断开主连接后 Web 显示 unauthorized，再次 open 输入一次密码后恢复。
客户端配置及 daemon 恢复登记未发现测试密码。停止 Web 路由和并发查询 daemon 状态均完成。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 420s ./...` 通过，含 CLI 232.038 秒、daemon 6.441 秒和真实 tmux 13.884 秒。
竞态集成覆盖首次上传连接计数、多个 PTY 附着共享项目转发、签名升级和回滚、断线恢复，以及 Web 和 SSH 独立资源的生命周期。
故障代理现在双向断开 SSH，确保空闲远端连接释放反向监听。签名升级与反向转发恢复专项连续两轮通过。
`go vet ./...`、gofmt、`git diff --check` 与 Linux/macOS amd64/arm64 的 `make cross` 通过。
容器使用本地签名包。macOS 原生交互、SSHFS 和具名临时转发的密码登录未执行。

## v0.9.0 发布前迁移验收（2026-11-17）

使用 v0.8.0 标签源码在临时目录构建旧二进制，与当前 v0.9.0 候选执行真实跨版本验收。
旧程序创建项目、受管理 tmux session、项目后台 TCP 和具名临时 TCP；升级后的
post-install 保留项目 UUID/revision、session/generation、pane ID/PID 和原始配置字节。
两条 TCP 监听恢复后均通过实际 HTTP 请求，受管理 skill 更新为当前内容。
旧程序继续读取未声明 HTTP 的配置。历史完整项目、client.yaml、overrides.yaml
在首次保存时完成转换并保留备份；项目身份与共享 TCP 定义保持一致。
显式停止旧 daemon 后再 post-install，停止标记及未运行状态保留。

迁移主流程沿用现有实现，配置/机器 schema 1 与 tmux runtime 2 保持不变。
旧项目 TCP 归属缺失时保持未知，显式 open --only forward 后复用原监听并补齐引用；
具名临时组的名称与停止入口保留。新增回归测试覆盖缺少 Resources 的恢复登记，
核对监听流量、临时组身份、原登记键及匿名项目归属保持未知。
临时配置、HTTP 监听、skill 根、状态目录与 tmux socket 均隔离，结束后停止测试服务。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：
CLI 237.907 秒、真实 tmux 14.199 秒、daemon 4.320 秒、配置 2.080 秒、安装更新 6.980 秒。
`make check cross build` 和 skill 校验通过；四平台构建覆盖 Linux/macOS amd64/arm64。
公开内容扫描覆盖 206 个源码/文档文件，凭据、私钥、个人路径及内部 IPv4 模式零命中。
本轮 Linux 实际运行，macOS 仅交叉构建；HTTP 新配置的旧程序读取和配置逆迁移
继续采用发布说明中的兼容备份策略，实际 SSHFS 挂载沿用既有验收边界。

## 内置 skill 同步与命令核对（2026-11-17）

内置 skill 已同步工作项/资源/连接查询、JSON items/connections、宽表和 PID 所在机器、
Web 生命周期及 push/pull。skill-creator 校验通过，实际构建的 skill show 内容与源文件
及 SHA-256 完整性标记一致。当前环境未发现已安装的 tdev skill 副本。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过，
AI skill 包实际执行 1.147 秒、CLI 集成 230.306 秒；其余包沿用有效缓存。
CLI 集成包含真实隔离 SSH/tmux 场景，以及 skill 的安装、受管理更新和冲突保护。
`make check cross build` 通过，覆盖 vet、格式、diff、脚本和四平台构建。
本轮修改内置说明，实际 Agent 的任务选择行为继续由使用反馈验证。
命令清单从逐级 help 核对，覆盖 90 个公开命令/分组条目，另核对内部 daemon serve。

## 工作项、资源与连接列表（2026-11-17）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过，
CLI 实际执行 234.369 秒、daemon 3.912 秒、Web 代理 1.044 秒；其余包沿用有效缓存。
本轮首轮全量运行的真实隔离 tmux 测试通过（15.353 秒），最终运行复用该结果。
端点展示与视图的最终专项竞态检查通过（CLI 1.060 秒）。
`make check cross build` 通过，包含 vet、gofmt、diff、脚本检查和 Linux/macOS
amd64/arm64 四平台构建。

真实隔离 CLI/SSH/tmux 覆盖工作项与 session 分类、只启用 TCP 或 Web 的项目、
独立临时转发、连接表与 ps 两个入口、JSON 连接数据、宽表归属、附着客户端数，
以及 detach 后会话继续 running、客户端数归零、连接列清空。
共享 TCP 监听测试覆盖两个项目的引用合并、前台引用释放、后台引用恢复及独立转发 ID。
渲染测试覆盖 Unicode 列宽、状态归一、连接去重、daemon 本机资源合并、
PID 变化后的连接 ID、JSON items 与文本对应，以及配置变更后运行端点的保留。
已修改列表用例的本机 tmux 查询使用私有 socket，SSH、配置根和 tmux 会话均隔离。
未启动项的旧断言改用 `--include-inactive`；连接去重夹具补齐 daemon 运行状态。

覆盖限制：旧 daemon 和旧客户端登记缺少资源引用，宽表归属可显示 `—`；
需使用当前程序重启 daemon 并重新建立相应资源后补齐。旧服务器缺少 tmux
客户端数字段时显示 `—`。快照只枚举 tdev 托管连接；SERVER 指 PID 所在的观测机器，
资源标签中的服务器指目标机器。SSHFS 使用已登记 helper PID，本轮未新增实际挂载验收。
macOS 本轮仅交叉构建。running 表示 session、监听或承载进程的生命周期状态，
应用健康仍由应用检查。较旧 OpenSSH 的实际 channel 枚举继续沿用既有兼容限制。

## 会话与转发分类列表（2026-11-16）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过，
CLI 集成实际执行 229.839 秒，其余包沿用有效缓存。独立执行
`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 ./internal/tmux` 通过（13.111 秒）。
`go vet ./...`、`gofmt -l cmd internal`、`git diff --check`、`make build` 和
`make cross` 通过，交叉构建覆盖 Linux/macOS amd64/arm64。

真实隔离 CLI/SSH/tmux 覆盖 `ls` 与 `session ls` 的服务器筛选、空列表、缓存、
未托管会话 warning，以及临时 TCP 转发的 ready 状态和完整映射。
默认文本列表省略临时转发；`forward ls` 保留其名称及运行状态。
真实 HTTP 服务验证 `web ls` 的 ready/stopped 状态、映射与客户端代理端口。
渲染测试覆盖中文对齐、反向和 IPv6 映射、两列独立续行，以及发现失败时保留运行中路由。
重复占位符的列定位断言已改为按列向后查找，避免两列均为 `—` 时误匹配。
临时配置预览验证四个列表入口，列表操作保持 daemon 未启动。

覆盖限制：项目 TCP 行展示配置状态 `configured`，当前 daemon 的共享项目转发
缺少可可靠关联到服务器和项目的运行归属；临时转发和 Web 路由展示已有运行状态。
映射描述声明及监听关系，应用健康由应用自身检查。macOS 本轮仅交叉构建。

## Web 服务默认自动启动（2026-11-16）

`autostart` 默认 true；省略、显式 true、显式 false 的配置解析与写回专项竞态测试
通过，非法字符串策略返回配置错误。真实 CLI 验证 daemon 启动后两个未 open 的项目
同时提供 HTTP，false 服务保持关闭；手动 open 补齐服务，重复打开复用，重启后
重新按项目策略筛选。web stop 本轮保持停止，下一代 daemon 对 true 服务重新启用，
配置改为 false 后再次重启保持关闭。自动扫描及服务打开保持私有 tmux 的 missing 状态。

真实隔离 SSH 验证离线启动时本机服务可用、发现失败进入 warnings，网络恢复后
远端 HTTP 路由自动 ready，临时告警清除，false 服务可由手动 open 补齐。
加强远端私有 tmux socket 核对的最终专项通过（2.575 秒）。并发调度测试覆盖服务器
独立重试、恢复告警清除、自动路由从声明重建，以及 stop 与未完成发现之间的竞争。
组合专项竞态测试通过：CLI 11.410 秒、daemon 2.121 秒、代理 1.042 秒、配置 1.198 秒。

终端重试及认证故障测试改用独立 SSH 夹具，精确计数与后台发现隔离；专项通过
（2.517 秒）。首次完整运行中出现一次 tmux 布局用例 server exited unexpectedly；
独立重跑整个真实 tmux 包通过（15.170 秒），该时序现象保留为稳定性跟踪项。

最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过；
CLI 集成 230.570 秒、真实隔离 tmux 14.226 秒、daemon 4.453 秒。
`make check cross build` 通过，包含 vet、gofmt、diff 检查、脚本检查，以及 Linux/macOS
amd64/arm64 四平台构建。本轮沿用临时配置根、SSH 身份及私有 tmux socket。

覆盖限制：自动发现按 daemon 代次执行，运行中新增或修改自动策略需 restart。
操作系统登录启动项与应用进程重启管理由各自的配置负责。macOS 仅交叉构建，
真实 macOS 自动发现、SSH agent 更换和长时间网络分区仍待运行验收。

## HTTP Web 服务转发（2026-11-16）

Linux amd64、Go 1.27.3、tmux 3.6。专项竞态测试通过，覆盖项目 HTTP 声明与
revision 写回、客户端 include 端口配置及写回、非法端口和域名、跨服务器域名冲突、
重复打开与变更拒绝、Host/路径/查询透传、应用 5xx 保留、隧道不可用 503。
真实本地 CLI 验证 `open --only web`、JSON、web status/stop 和 tmux missing 状态。

WebSocket 专项通过真实 HTTP upgrade 和双向文本帧验证，停止路由后连接关闭且
固定代理端口释放。SSE 专项在上游请求结束前读取首条事件，取消客户端后上游收到
context 取消。真实隔离 sshd 验证 HTTP 传输、应用 500 及重复 open 保持 SSH 连接、
域名冲突保持原路由、shell lease 释放后 Web 存续、断线 503 和自动恢复、daemon
restart 恢复，以及显式 stop 清除恢复登记。SSH 身份、配置根和 tmux socket 均隔离。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，
CLI 集成 238.148 秒、真实隔离 tmux 14.346 秒。
随后按最终源码重复全量检查时，升级集成的“不兼容握手后执行操作”断言出现一次失败；
该次其余包及 Web 测试通过，真实 tmux 15.129 秒。独立执行
`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 150s ./internal/cli -run '^TestUpgradeWithActiveSSHAndForwards$'`
通过（64.810 秒）。该升级用例的并发时序稳定性保留为待跟踪项。
`make build`、`make check` 和 Linux/macOS amd64/arm64 四平台 `make cross` 通过。
变更文件的私人路径、私钥、常见凭据 token 和私网 IPv4 模式扫描无命中。

覆盖限制：macOS 仅交叉构建；浏览器实际的 localhost DNS、前端开发服务器 HMR、
OAuth/base URL、跨域 Cookie 及真实公网长时间网络分区待应用级验收。WebSocket/SSE
使用隔离 HTTP 服务，SSH 恢复使用本机故障注入代理。临时隧道预分配与 OpenSSH
绑定之间的端口竞争按失败状态报告；该竞争及磁盘写入失败尚未故障注入。恢复时
固定代理端口占用通过 warning 报告，保留原登记；释放端口后可 restart 重试。

## 0.8.0 开发构建与历史配置迁移（2026-11-15）

云端终端用例确认 tmux 会以光标定位替代输出标记后的 CRLF。测试夹具增加 VT 完整行
验证，覆盖 ASCII/Unicode、命令回显与前缀误匹配；竞态单测及真实两次断线专项通过
（7.414 秒），make check 通过。标题协议继续按原始输出验证。

私有 SSH 夹具补齐隔离 HOME 下的 UTF-8 locale、Bash/Zsh 启动文件和短提示符，
以 C locale 启动客户端验证两次断线、取消重连及 open 创建向导（15.253 秒通过）。
新增真实 SSH 登录 shell 专项，检查 C.UTF-8、短提示符和 UTF-8 charmap。

旧版 tmux 停止最后一个会话时，成功返回空列表按 missing 处理；确定性空列表回归及
完整真实 tmux 竞态测试通过（12.650 秒），make check 和四平台 make cross 通过。

源码默认值、Makefile 和 README 基础版本统一为 0.8.0；四平台开发构建及静态检查通过。
`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，
CLI 227.052 秒、真实隔离 tmux 13.464 秒。

使用真实 0.7.0 安装的配置副本，在 Linux amd64 和 macOS arm64 上运行开发二进制，
隔离 tmux socket 并关闭 skill 写入。兼容读取保持项目模型一致；post-install 保持原 YAML
字节不变。首次 project set 自动转换 12 份旧项目配置，UUID、窗口、pane、布局、命令和
端口模型保持一致，revision 各增加一次。本机首次 setup 将旧客户端配置迁入 config.yaml，
两个服务器及全局 SSH/重连设置保留，legacy 备份与原文件一致。

随后实际双端替换与迁移成功，实际客户端声明与已测试副本一致；新 daemon 摘要匹配
已安装程序，原有五条转发恢复 ready。远端所有 tmux pane ID、PID 与 session ID
在升级前后完全一致，两个既有远端服务器的项目查询成功。

迁移语义为兼容读取、首次保存转换；post-install 负责 tmux/daemon 更新，配置文件的
完整格式转换需通过保存触发。未测试 macOS amd64 原生运行及本次配置迁移的反向回滚。

## 开发构建版本验收（2026-11-15）

`make check` 通过，新增隔离 Git 仓库测试覆盖无仓库、无提交、干净提交、匹配正式 tag、
暂存及未暂存修改、未忽略的新文件和忽略的 bin/dist 产物。
`make build cross` 通过，实际 Linux CLI 与四平台二进制均包含
`0.7.0-git.dc7f5122f013.dirty`。`make -n release VERSION=0.7.0` 确认 cross
与签名 manifest 继续使用 `0.7.0`；本轮未执行签名发布。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，
CLI 225.008 秒、真实隔离 tmux 13.758 秒；环境为 Linux amd64、Go 1.27.3。
macOS/arm64 与 amd64 完成交叉构建，尚未进行原生运行或双端手动替换验证。

## 统一客户端配置与 override 验收（2026-11-15）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s -json ./...` 最终通过，含子测试 371 项通过，fish 因缺少解释器跳过。CLI 集成 221.375 秒，真实隔离 tmux 13.879 秒，配置专项 1.971 秒；Linux amd64、Go 1.27.3、tmux 3.6，使用临时 HOME/配置根、临时 SSH 身份和私有 tmux socket。`make check`、四平台 `make cross` 和本机 `make build` 通过。新增客户端源码、测试和指南的敏感信息模式扫描无命中，文档本地链接检查通过。

客户端专项覆盖单文件同时声明本机项目、远端服务器及 local/remote override；端口监听覆盖、关闭规则、附加转发与挂载目录展开。验证主机 API 返回原始定义，客户端合并保持共享项目不变。client.include 覆盖片段写回和注释保持、未知字段、非法目标或端口、自包含、文件缺失、重复服务器和递归 include 拒绝。项目与客户端并发编辑同一主配置时，保留修改或返回明确冲突。

身份测试验证首次成功合并后写入私有绑定，其他目标保持未绑定；同名项目 UUID 变化拒绝旧偏好。reset 同时清除声明和绑定，失败的合并保持未绑定。未绑定标记在连接和 override 的深复制中保留；项目编辑删除端口后，清理对应监听偏好并保留挂载设置。

迁移测试保留旧服务器、override 和项目 UUID，以 .legacy.bak 保存原始文件，向主配置迁入声明并保持默认项目发现。新文件中没有项目 UUID。已有 client 块时使用新配置来源，向导写回条目所在文件，省略默认参数。

真实隔离 SSH/TCP 验证手写 client.include、重新运行 setup 保留未绑定偏好、远端主机自身的 local override 不进入项目 API，以及客户端覆盖端口上的双向数据收发。override 修改写回片段并保留注释。既有真实 SSH/PTY 向导、转发、tmux、安装与回滚测试继续覆盖统一写回路径。

覆盖限制：macOS 仅交叉构建；新挂载配置的路径展开和身份保护完成自动验证，真实 SSHFS/macFUSE 挂载沿用既有待验收项。多文件源配置与内部身份绑定分别原子提交，部分失败返回 PARTIAL_SUCCESS；突然断电的恢复尚未注入验证。外部编辑器未参与 tdev 文件锁，最终内容比较与替换之间的竞争窗口沿用项目配置限制。

## 手写项目配置与多文件验收（2026-11-15）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s -json ./...` 通过，含子测试 352 项通过，fish 因缺少解释器跳过。CLI 集成 219.125 秒，真实隔离 tmux 14.691 秒，配置专项 1.742 秒。随后补充的显式 localhost/IPv6、自动身份隐藏与 include 符号链接三个专项通过 `go test -race ./internal/config`；最终配置专项 1.696 秒。

覆盖主配置单文件、多项目片段、默认目录扫描、相对 include、空 glob、缺失文件、重复包含、自包含、嵌套 include 拒绝，以及重复项目的双来源诊断。严格解析覆盖重复 key、未知字段、内部字段误写、多文档、YAML 别名、非法目录、端口和分屏。损坏的默认 projects 目录返回配置错误，post-install 故障注入回归通过。

写回测试覆盖共享文件中其他项目、注释、简写和顺序保持；12 个相同 revision 更新仅一个成功；不同项目并发编辑同一文件均保留修改。手工变更递增 revision，纯注释保持身份与 revision，过期写入和回调期间的外部编辑返回冲突。备份保留原始文件内容并使用 0600 权限。旧格式在首次更新时备份转换，保留原 UUID、窗口标识和 revision 连续性。生成的 pane 和转发标识保留在内部记录。

新增真实隔离 SSH/tmux 用例验证主配置 include、手写 row 分屏、配置文件改名后继续识别已有会话、save 写回共享文件、保留其他项目注释、手工修改后的 revision 检测及已有会话恢复。测试使用临时配置与 HOME、临时 SSH 身份、独立 tmux socket 和 `/dev/null` 配置；Linux amd64、Go 1.27.3、tmux 3.6。

`make check`（vet、gofmt、diff 与脚本语法）及 Linux/macOS amd64/arm64 四平台 `make cross` 通过。新增配置源码、测试和指南的凭据、私人路径及私网 IP 模式扫描无命中。

覆盖限制：macOS 仅交叉构建，原生文件锁与 tmux 交互待实测。外部编辑器不参与 flock，源文件最终比较与原子替换之间仍有很短的竞争窗口。配置与内部记录使用两个原子文件提交；内部记录提交失败通过 PARTIAL_SUCCESS 报告。窗口配置修改继续在新建会话生效，已有会话保持原运行内容。

## AI skill 分发验收（2026-11-14）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s -json ./...` 全部通过，含子测试 326 项通过，fish 子测试因缺少解释器跳过。CLI 集成 207.571 秒、真实隔离 tmux 12.809 秒、updater 7.602 秒。原生环境为 Linux amd64、Go 1.27.3、tmux 3.6；测试使用临时 HOME、配置和状态根、临时 SSH 身份、私有 tmux socket 与 `/dev/null` 配置。CLI 测试 PATH 对实际 agent 命令做隔离，保留其他工具。最终隔离方式下再次执行真实远端确认、post-install 迁移、逐项终端确认和无 agent/无终端用例，竞态专项 81.038 秒通过。

检测测试覆盖 PATH 命令、默认及自定义配置目录，验证检测阶段只读。无 agent 时即使显式授权也不创建 agent 目录。JSON、无终端和 none 模式跳过写入，`-y` 保留独立的 skill 确认；显式 detected 模式安装检测到的候选。真实 PTY 测试覆盖逐 agent 接受、拒绝及默认拒绝，拒绝项不创建 skill 目录。签名 bootstrap 验证显式授权及 `curl | sh` 从控制终端逐项确认；远端安装默认跳过，前台客户端确认后在 SSH 目标用户目录写入，逐文件核对内置内容。

生命周期测试覆盖 skill 首次安装、内容更新及回退、相同内容保持 inode、人工编辑和同名文件保留、符号链接及目录冲突、单目标失败后继续、并发锁与取消、环境和自定义路径校验、旧版 Codex 目录参与后续检测，以及 JSON 部分成功详情。本机签名安装、相同内容重装、活跃 SSH/PTY、端口转发、升级与回滚回归通过；tmux 迁移失败时后续 daemon 和 skill hook 仍执行。

`make check`（含 vet、gofmt、diff 和 shell 语法）、Linux/macOS amd64/arm64 四平台 `make cross`、skill-creator 格式校验均通过。校验器所需 PyYAML 使用临时虚拟环境。变更文件及新增内容模式扫描未发现凭据、私人路径或私网地址。

覆盖限制：尚未在实际 Codex、Claude Code 和 Pi 会话中人工验收 skill 的发现、同名来源去重及自动触发；macOS 仅完成交叉构建。skill 内容跨版本同步由生命周期测试验证，签名集成中的不同版本程序由当前源码注入版本号构建，真实历史签名发布包的 skill 回滚链待验收。回滚到尚未内置 skill hook 的历史版本时保留现有 skill。

## v0.7.0 版本验收（2026-11-13）

版本包含目录创建确认与客户端标题过滤，Makefile、源码、README 和发布说明统一为 0.7.0。

当前工作区完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s -json ./...` 通过，含子测试 314 项通过，fish 子测试因缺少解释器跳过；CLI 210.432 秒、真实隔离 tmux 13.438 秒。原生环境为 Linux amd64、Go 1.27.3、tmux 3.6。`make check` 与 Linux/macOS amd64/arm64 四平台 `make cross` 通过，构建信息与目标平台一致；Linux amd64 产物 JSON version 返回 0.6.0、协议与项目 schema 1、post-install-v1。本轮完整测试日志保留在本机临时目录。

版本同步至 0.7.0 后，`make check`、`make cross` 与 `make build` 再次通过，本机构建和 Linux amd64 交叉构建产物均返回版本 0.7.0。公开候选文件、文件名及四平台二进制敏感标记扫描通过。功能源码沿用上述完整回归版本，标签流水线对最终发布提交再次执行完整验收。

历史版本兼容专项从 `v0.6.0` 标签源码构建旧程序，使用临时配置、状态根、私有 tmux socket 和 `/dev/null` 配置创建 schema 1 会话，再由当前程序执行 post-install 迁移至 schema 2。旧程序再次 post-install 返回 PARTIAL_SUCCESS（退出 9），真实 PTY 附着返回 PROTOCOL_INCOMPATIBLE（退出 8）。迁移前后 pane ID、PID 与 session generation 一致。该专项验证旧程序面对新会话配置的行为；签名安装器的完整跨版本回滚链仍待补验。

现有签名升级回归的不同版本程序均从当前源码注入版本号构建。v0.7.0 发布说明记录先升级客户端再升级服务端、重新附着要求及 schema 回滚限制；恢复原会话使用支持 schema 2 的版本。macOS 原生终端与完整嵌套 tmux 的交互、自动逆迁移及真实历史签名包的完整回滚链仍待验证。

公开候选文件及文件名模式扫描未发现私钥、访问令牌、个人目录或私网 IP；README 的一处内部域名模式命中经复核为通用服务地址示例。该检查覆盖当前文件，提交元数据与发布 CI、签名产物需在实际提交发布时复查。

GitHub 的 [v0.7.0 发布流水线](https://github.com/JourneyBean/tdev/actions/runs/43404359450) 全部通过，测试及发布构建使用同一提交 `e45ae36`。CLI 完整竞态集成 167.058 秒、真实 tmux 13.172 秒、daemon 3.956 秒、updater 10.394 秒；同提交的 main 流水线也通过。四平台签名包共 14 个附件已公开，[Release](https://github.com/JourneyBean/tdev/releases/tag/v0.7.0) 设为 latest。匿名下载验证通过可信公钥、Ed25519 manifest 与 SHA256SUMS 签名、全部摘要及压缩包内容检查；临时在线安装返回 0.7.0，post-install 两项处理成功。公开 CI 日志扫描未发现私钥、访问令牌或内部环境标识，提交及标签使用公开 noreply 身份。

## 项目目录创建确认（2026-11-11）

真实隔离 SSH 与 PTY 项目管理回归通过：目录缺失时默认拒绝并重新输入路径，确认后递归创建含中文、空格、引号及 shell 元字符的多层目录并保存远端项目；Ctrl-C 取消确认时目录和项目均保持未创建。JSON 非交互 create 遇到缺失目录返回配置错误、退出 2，目录保持未创建。本机 shell 回归覆盖 `~/` 展开、重复创建、已有文件、失效符号链接、非法路径、mkdir 失败及 shell 取消分类。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 214.983 秒、真实隔离 tmux 13.114 秒。`go vet ./...`、`gofmt -l cmd internal`、`git diff --check`、Linux/macOS amd64/arm64 四平台 `make cross` 与 `make build` 通过。新增目录创建交互实测位于 Linux；macOS 仅交叉构建，受限账号和只读远端文件系统上的创建失败尚待实测。

## v0.6.0 版本验收

2026-11-10：源码、Makefile、README 与发布说明统一为 0.6.0。`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s -json ./...` 全部通过，含子测试 269 项；CLI 211.029 秒、daemon 3.231 秒、真实隔离 tmux 13.224 秒、updater 7.555 秒。覆盖签名安装后处理及重试、活跃终端配置迁移、升级回滚、服务器临时 L/R 转发、后台恢复、前台退出清理和项目映射编辑。`make check`、Linux/macOS amd64/arm64 四平台 `make cross` 与 `make build` 通过；临时配置下构建产物 JSON version 返回 0.6.0、post-install-v1，协议及项目 schema 均为 1。

原生环境为 Linux amd64、Go 1.27.3、tmux 3.6、OpenSSH 10.2。测试使用临时配置和状态根、临时 SSH 身份、私有 tmux socket 与 `/dev/null` 配置；fish 未安装，对应子测试跳过。macOS 原生交互、OpenSSH 10.3+ 实际通道、真实历史发布包回滚及 FUSE 等覆盖边界见本记录对应章节。

公开文件、文件名与四平台二进制扫描未发现凭据或内部环境信息泄漏。五处模式命中经复核为既有产品迁移名称与通用测试路径；提交与标签使用公开 noreply 身份。

2026-11-10：首次标签 CI 在 tmux 3.3a 的服务退出用例失败，已退出 pane 的 pane_dead_status 为空。临时解包 Debian tmux 3.3a 复现，延长等待仍为空；改为验证 pane_dead、保留输出及启动计数后，专项连续 10 轮通过。完整 tmux 回归随后暴露分屏用例的同类断言，统一调整后通过。tmux 3.6 完整竞态回归通过，make check 与 actionlint v1.7.12 通过。补发使用 Go test overlay 读取兼容测试夹具，生产源码继续取原 v0.6.0 标签。CI 同时修复提交 SHA 读取时的目录归属检查和命令替换错误遗漏。

2026-11-10：GitHub 的 [v0.6.0 发布流水线](https://github.com/JourneyBean/tdev/actions/runs/42823868357) 全部通过，CLI 完整竞态集成 193.966 秒、真实 tmux 17.942 秒、daemon 4.520 秒、updater 11.335 秒。测试检出原标签提交，构建明确检出同一提交 52b5e5b；测试覆盖文件仅调整 tmux 断言。Linux/macOS amd64/arm64 四平台签名包共 14 个附件已公开，Release 设为 latest。匿名下载验证通过可信公钥、Ed25519 manifest 与 SHA256SUMS 签名、全部摘要及压缩包内容检查；临时在线安装返回 0.6.0，post-install 两项处理均成功。公开发布与 CI 日志扫描未发现凭据或内部环境标识。

并行 main 校验曾在 R 转发恢复用例耗尽 20 次重试；发布任务的该用例及全部包随后完整通过。该次失败记录作为恢复时序的验收观察保留。

## v0.5.0 版本验收

2026-11-10：源码、Makefile、README 与发布说明统一为 0.5.0。`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，含子测试共 248 项；CLI 173.324 秒、daemon 2.945 秒、真实隔离 tmux 9.192 秒。覆盖本地和远端签名升级/回滚、活跃终端重连、L/R 映射恢复、ps 汇总与操作分配、停止状态保持及标题提醒。`make check`、四平台 `make cross` 与 `make build` 通过；构建产物 JSON version 返回 0.5.0、ps-v1，协议及 schema 均为 1。

原生环境为 Linux amd64、Go 1.27.3、tmux 3.6、OpenSSH 10.2。fish 未安装，对应子测试跳过；OpenSSH 10.3+ 的实际通道、macOS 原生交互与真实 FUSE 等限制见“尚未完成的环境或人工验收”。公开文件及待推送历史扫描未发现凭据、内部环境标识或私人页面引用；两处路径命中为通用测试示例。提交与标签使用公开 noreply 身份。

2026-11-10：GitHub 的 [v0.5.0 发布流水线](https://github.com/JourneyBean/tdev/actions/runs/42668096233) 全部通过，云端 CLI 完整竞态集成 167.747 秒、真实 tmux 13.741 秒，CI 使用 tmux 3.3a。Linux/macOS amd64/arm64 四平台签名包共 14 个附件已公开，Release 设为 latest。匿名下载验证通过可信公钥、Ed25519 manifest 与 SHA256SUMS 签名、全部摘要及压缩包内容检查；临时在线安装的 Linux amd64 程序返回 0.5.0。公开发布与 CI 日志扫描未发现凭据或内部环境标识。

2026-11-09：审计开始时工作区、暂存区及未跟踪文件均为空，验证对象为 `5546ef3`。重点复查本地 daemon、open 功能选择与 tmux 标题提醒，未发现确定的阻断问题。`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，含子测试共 238 项通过；CLI 115.301 秒、daemon 2.205 秒、真实隔离 tmux 8.557 秒。`make check`、四平台 `make cross` 和 `make build` 通过，构建产物 JSON version 返回 0.4.1、协议及 schema 均为 1。原生环境为 Linux amd64、Go 1.27.3、tmux 3.6，真实 SSH/PTY 与 tmux 使用临时配置及私有 socket。fish 未安装，对应 shell 路径子测试跳过；真实 FUSE、macOS 原生交互、终端焦点渲染及多客户端限制沿用下文验收边界。

2026-11-09：标题提醒已接入托管项目与 scratch 的创建及附着路径。真实隔离 tmux/PTY 回归验证失焦当前窗口 bell、焦点恢复只清除当前窗口补充标记、其他窗口原生及补充提醒继续保留、逐窗口切换清除、聚焦时当前窗口 bell 沿用原生已读逻辑，以及 60 秒周期刷新下事件立即更新 OSC 标题。配置回归验证继承的全局 hook 保留、重复设置幂等、普通 session 与全局标题/hook 保持原状、scratch 自动设置。真实本机与隔离 SSH 的 CLI 附着回归验证旧托管 session 自动补齐、重新附着保留补充标记、焦点事件输入、bell 到 OSC 标题输出和聚焦后的多窗口提醒保留。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，CLI 集成 122.227 秒、真实 tmux 测试 8.382 秒。`go vet ./...`、`gofmt -l cmd internal`、`git diff --check` 与四平台 `make cross` 通过。原生执行环境为 Linux、tmux 3.6；焦点事件由 PTY 注入，真实终端和多客户端的覆盖限制见“尚未完成的环境或人工验收”。

2026-11-09：标题提醒调研使用 Linux、tmux 3.6、独立临时 socket、`/dev/null` 配置及真实 PTY，记录 11 个阶段，7 项核心断言通过。A、B 后台窗口依次输出 BEL 后，session 提醒为 `0!`、`0!,1!`；切到 A 后保留 `1!` 和带 `[!]` 的 OSC 标题，切到 B 后提醒为空并发送普通标题。刷新间隔设为 60 秒，各后续阶段在 0.5 秒采集窗口内捕获事件更新；标题内容相同时省略重复发送。当前窗口在聚焦和失焦时输出 BEL 均未留下提醒；注入焦点进入/离开事件可改变 focused 标志。activity 监控下普通输出产生 `0#`，切换至该窗口清除。候选方案尚未接入 tdev；真实 agent 信号、外层终端渲染、SSH 全链路、嵌套 tmux、多客户端和其他版本待验证。本轮未修改 Go 产品代码，未重跑产品构建与 Go 测试。协议和原始结果保存在 `.summary-web/evidence/`。

2026-11-08：`ls` 文本输出将尚未启动或已停止的项目状态显示为 `inactive`，JSON 与缓存沿用 `missing`。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成用时 128.087 秒、真实隔离 tmux 测试用时 3.998 秒；跨服务器列表集成验证新文案。`make check` 与 `make build` 通过。执行环境为 Linux，本次仅调整列表展示。

## v0.4.1 版本验收

2026-11-08：默认构建、源码版本与发布说明统一为 0.4.1。`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，真实隔离 SSH/PTY 的 CLI 集成用时 134.853 秒、tmux 用时 6.573 秒、安装升级测试用时 8.102 秒，覆盖交互 shell 启动与继续输入、分屏、过期收据迁移和回滚、跨服务器列表文案及连续断线重连。`make check`、`make cross` 和 `make build` 通过；Linux amd64 构建的 JSON version 返回 0.4.1，协议及 schema 均为 1。公开文件与文件名扫描未发现凭据或内部环境标识。

2026-11-08：GitHub 的 [v0.4.1 发布流水线](https://github.com/JourneyBean/tdev/actions/runs/42511212633) 全部通过，云端 CLI 完整竞态集成用时 168.360 秒、真实 tmux 用时 8.052 秒、安装升级测试用时 11.406 秒。四平台签名包共 14 个附件已公开，Release 设为 latest。匿名下载验证完成可信公钥、Ed25519 签名、全部摘要与压缩包内容校验，并在临时目录在线安装 Linux amd64，JSON version 返回 0.4.1。公开流水线日志扫描未发现凭据或内部环境标识。

原生执行环境为 Linux amd64、Go 1.27.3、tmux 3.6；Linux/macOS amd64/arm64 四平台交叉构建通过。macOS 原生 shell、实际 nvm 配置、真实跨文件系统迁移与中断恢复等人工验收限制继续适用，见“尚未完成的环境或人工验收”。

## GitHub CI 与发布验收

2026-11-08：GitHub workflow 通过 actionlint v1.7.12 校验。临时夹具的 14 个用例覆盖稳定标签格式、前导零及注入字符串拒绝、源码版本一致性、缺失及错误签名密钥、调试日志限制、临时密钥清理、GitHub 下载及升级来源，以及上传失败时保持草稿状态；测试密钥均在临时目录生成并清理。

完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 123 秒，包含真实隔离 SSH/tmux；`make check` 通过。原生执行环境为 Linux。上传步骤的本地夹具使用模拟 gh。

首次 GitHub Ubuntu Runner 执行在终端标记断言失败，日志包含长提示符、非 UTF-8 显示和 tmux 重绘控制序列。测试任务改为 Go Bookworm 容器中的独立普通用户，使用 C.UTF-8 与简短提示符；完整真实终端测试继续执行。调整后的 workflow 通过 actionlint v1.7.12，Linux `make check` 与完整竞态集成回归通过，CLI 集成约 122 秒。云端测试、签名构建及公开附件需在目标 workflow 运行中核验。

Bookworm 云端运行通过 SSH、CJK 与连续断线测试后，本机 scratch 用例仍因标记与换行之间的 ANSI 清行序列失败。文本匹配增加 ANSI 规范化，回归覆盖清行序列、Unicode、命令回显拒绝，以及 OSC 标题原始字节保留与缺失拒绝。v0.3.0 补发使用仅替换该测试文件的 Go overlay，原标签生产源码保持不变。

2026-11-08：修复后的 main CI 与 v0.3.0 补发均在 GitHub 成功，补发 CLI 完整竞态集成约 156 秒。v0.3.0 已公开并成为 latest。匿名资产 API 下载的 14 个附件通过独立公钥、Ed25519 签名、manifest、SHA256SUMS 和四平台压缩包内容校验；macOS arm64 与 Linux amd64 的隔离签名安装均返回 0.3.0。常规下载地址验收遇到 GitHub 边缘节点 504，新增公开下载验证 workflow 用于云端在线重验。Linux arm64 与 macOS amd64 产物完成交叉构建及文件校验。

## v0.4.0 版本验收

2026-11-08：默认构建、源码版本与发布说明统一为 0.4.0。版本更新后的完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 全部通过，CLI 集成用时 125.169 秒、真实 tmux 用时 4.891 秒、安装升级测试用时 5.401 秒，覆盖连续断线重连、会话命名兼容、分屏、本机自动转发、状态迁移与两版回滚。`make check`、`make cross`、`make build` 通过；构建产物 JSON version 返回 0.4.0，协议及 schema 均为 1。公开文件与文件名扫描未发现凭据或内部环境标识。

原生执行环境为 Linux amd64，四平台完成交叉构建。macOS 原生交互、跨文件系统迁移、中断恢复等覆盖限制见“尚未完成的环境或人工验收”。

2026-11-08：GitHub 的 [v0.4.0 发布流水线](https://github.com/JourneyBean/tdev/actions/runs/42503800547) 全部通过，云端 CLI 完整竞态集成用时 133.562 秒、真实 tmux 用时 6.046 秒、安装升级测试用时 5.626 秒。四平台签名包共 14 个附件已公开，Release 设为 latest。公开下载验证通过匿名版本下载地址校验可信公钥、Ed25519 签名、全部摘要及压缩包内容，并在临时目录在线安装 Linux amd64，JSON version 返回 0.4.0。公开流水线日志扫描未发现凭据或内部环境标识。

同一提交的首次 main CI 在 `TestConcurrentEnsureSaveAndStop` 中报告 `tmux list-sessions: server exited unexpectedly`；[main CI 的完整重跑](https://github.com/JourneyBean/tdev/actions/runs/42503800626) 通过，发布标签的独立完整测试也通过，保留该偶发失败记录。

## v0.3.0 版本验收

2026-11-08：默认构建、源码及发布说明统一为 0.3.0。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 179 秒，包含真实隔离 SSH/tmux 分屏、保存恢复及诊断回归。`make check`、`make cross`、`make build` 通过；最终二进制 JSON version 返回 0.3.0、pane-layout-v1，协议及 schema 均为 1。四平台二进制格式及架构校验通过，新增内容、文件名与构建路径扫描未发现凭据或内部环境标识。原生执行环境为 Linux；macOS 原生交互、实际 FUSE 挂载及极小终端尺寸下布局恢复待对应环境验证。

## doctor 自然语言诊断验收

2026-11-08：普通 `doctor` 与指定项目输出自然语言结论、影响和处理建议；`--json` 保留结构化数据。单元测试覆盖未启动会话、初始化未完成、可选依赖缺失、离线缓存、客户端覆盖错误、配置读取失败及 JSON 输出分流。真实隔离 SSH/tmux 验证全局及指定项目解释同名未托管会话，JSON 保留原始 warning。列表终端回归检查最终刷新内容及 syncing 提示消失，适配健康服务器省略 synced 尾注的展示。

完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 125 秒；最终定向 doctor、跨服务器列表与离线刷新回归通过。`make check`（go vet、gofmt、diff 与脚本语法）和 `make build` 通过。构建产物以临时配置及私有 tmux socket 验证普通文本和 JSON。原生执行环境为 Linux；本轮验证输出解释，实际 FUSE 挂载及 macOS 原生显示待对应环境验证。

## ls 表格验收

2026-11-08：scratch 列表每个会话只显示一行，移除目录下方的恢复命令提示。表格对齐测试通过；临时配置和独立 tmux socket 的构建产物冒烟验证表头、分隔线及单行 scratch 输出。12 项真实 tmux 测试以 `go test -race -count=1 ./internal/tmux` 通过。`go test -race ./...`、`go vet ./...`、`gofmt -l cmd internal` 和 `git diff --check` 通过，CLI 集成约 125 秒。原生验证环境为 Linux，macOS 显示待实测。

2026-11-06：列表增加独立 FORWARDS 列，以 `监听地址:端口 -> 目标地址:端口` 展示 L 方向，R 使用 `<-`，隐藏映射 ID；多条映射按列向下排列。单元测试验证中文对齐、首条映射同行、后续映射列对齐、双向箭头、IPv6 方括号及 ID 隐藏。真实隔离 SSH/PTY 定向回归通过，覆盖表头、空服务器行、中文名称列宽、缓存先显示与远端放行后刷新、离线缓存及 warning 状态行。构建产物使用临时配置创建本机项目后，实际 ls 输出 SERVER、NAME、TYPE、STATUS、DIR、FORWARDS 六列。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 122 秒，包含真实隔离 SSH/tmux；`make check`、`make build` 与四平台 `make cross` 通过。原生执行环境为 Linux；macOS 原生显示及窄终端下长路径换行待实测，管道保留完整路径。

## pane 分屏验收

2026-11-06：真实私有 tmux socket 测试覆盖横向与纵向嵌套、不同目录（含空格及中文）、不等比例布局、启动命令只执行一次、服务输出保留、手动新增 pane、保存后停止与重建，以及合并为单 pane 后再次保存仍保留命令。缺失 pane 目录时会话保持 missing。旧版服务窗口缺少 pane 身份时拒绝猜测命令归属，补齐原 pane 标记后保存成功。真实隔离 SSH 验证分屏定义读写、ensure/save，以及缺少 pane-layout-v1 的服务端在写入前被能力检查拒绝。

11 份配置使用最终构建产物完成独立隔离冒烟，共 38 个窗口、42 个 pane。核对窗口名称、目录、pane 数量和 save；启动服务替换为无害标记命令，测试前后既有 tmux pane 身份一致。迁移保留原配置及备份，实际服务命令的应用行为未在冒烟中运行。

完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`、`make check`、`make build` 和四平台 `make cross` 通过。原生执行环境为 Linux；macOS 分屏原生交互及极小终端尺寸下的布局恢复待对应环境实测。布局按可用单元格近似恢复；空间不足时保留 incomplete 会话供检查。

## v0.2.1 版本验收

2026-11-06：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 120 秒，包含真实隔离 SSH/tmux 与连续断线重连。`make check`（go vet、gofmt、diff 与脚本语法）、四平台 `make cross`、`make build` 通过；构建产物 JSON version 返回 0.2.1，协议与 schema 均为 1。发布改动与文件名已检查，敏感信息及内部环境标识扫描未发现问题。原生执行环境为 Linux，macOS 仅完成交叉构建。

## GitLab CI 发布验收

连续断线重连用例在 Linux 上启用竞态检测连续通过 5 次，使用真实隔离 SSH/tmux。两次断线都从第 1 次重试开始，并各自验证恢复后的多语言终端输出。基于发布源码的修复通过 `make check` 与完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`，CLI 测试用时约 118 秒。

2026-11-06：固定源码快照完成 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`、`go vet ./...`、四平台 `make cross` 和 `make build`，CLI 集成约 123 秒，包含真实隔离 SSH/tmux。工作区的 `make check`、新增脚本语法与格式检查、diff 检查通过；GitLab YAML 已用仓库现有 YAML 解析器检查，官方 Go CI 镜像标签可解析。

新增 TLS 模拟 GitLab API 验证 14 个产物的上传与 Release 链接、部分上传失败后的续传、同版本摘要冲突保护、已有 Release 保留、鉴权失败、错误信息中的 token 排除及下载重定向移除 job token。篡改二进制、压缩包、清单签名和校验表均在网络请求前被拒绝。签名构建脚本测试覆盖受保护 tag、版本一致性、公钥匹配、调试追踪拒绝、临时密钥清理和原密钥保留。实际生成的安装脚本验证 GitHub 默认来源、GitLab 版本下载及 latest 升级来源、显式覆盖和 URL 引用；不安全来源被拒绝。

尚未在实际 GitLab 项目执行流水线、实例 CI Lint、包上传及 Release 创建；Runner 权限、File 变量、受保护 tag、包存储和匿名下载地址需在目标项目完成首发验收。本轮原生验证环境为 Linux，macOS 产物完成交叉构建。

## scratch 临时会话验收

统一 open 入口（2026-11-06）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成约 123 秒；`make check`、四平台 `make cross` 和 `make build` 通过。帮助参数更新后补测命令边界与 scratch 补全通过。真实本机和隔离 SSH/PTY 验证 `open debug` 与 `open local/debug`、`open dev/debug` 恢复 scratch，远端缓存未收录的新名称通过实时查询找到。远端 scratch 在实际 SSH 断线后恢复，detach 后再次 open 正常；缓存中的已结束 scratch 返回 SESSION_NOT_FOUND。本机裸名称与带服务器前缀的同名项目/scratch 均返回 SESSION_CONFLICT，原 scratch 保持存在，项目会话保持 missing；scratch 配合 --mount 返回参数错误。旧 scratch --attach 参数返回未知参数错误；裸名称和带服务器前缀的 scratch 补全均通过。机器接口的 attach 保留为 SSH 终端传输入口。

完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...` 通过，CLI 集成用时约 117 秒；`make check`（含 go vet、gofmt 与 diff 检查）、四平台 `make cross` 和 `make build` 通过。

2026-11-06：本机和隔离 SSH/PTY 的真实 tmux 用例通过，覆盖指定名称和目录创建、JSON 返回、默认唯一名称、64 字符名称、重名冲突、普通会话名称占用保护、项目归属隔离、按名称恢复、detach 后保留、最后一个 shell 退出后消失，以及失效 generation 拒绝附着。ls 覆盖全部、project/scratch 类型筛选、服务器筛选和远端离线时保留 scratch 缓存及时间戳。

新增真实 PTY 回归确认 tmux 内创建 scratch 后 switch-client 进入新会话，原会话的 session ID、generation 和逻辑名称保持不变；标记命令显式指定新会话目标。远端附着经历实际 SSH 断线后恢复原会话，再 detach、按名称恢复及退出，均通过。原生执行环境为 Linux；macOS 仅交叉构建，原生 tmux 交互待对应环境实测。旧服务端缺少 scratch-v1 时沿用现有能力门禁，scratch_warning 升级提示分支尚无独立旧版本集成用例。

## v0.2.0 版本验收

2026-11-05：默认源码运行与 make build 产物的 JSON version 均返回 0.2.0，协议与 schema 继续为 1。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、`make cross` 和 `make build` 通过；CLI 集成约 109 秒，包含真实隔离 SSH/tmux 和 zsh 目录补全回归。源码、构建默认值、README、安装说明及发布说明已复查。原生执行于 Linux，macOS 的 amd64/arm64 产物完成交叉构建。

## v0.1.0 项目入口与 API 验收

zsh 目录补全回归（2026-11-05）：诊断日志中的 shell_glob_no_match 定位到登录 shell 对未匹配目录通配符的处理。真实隔离 SSH 使用临时测试身份的强制命令将收到的命令交给 zsh，先复现原始 glob 错误，再验证通过 sh -c 执行的补全脚本。空目录、无匹配、~/proje、隐藏目录显式前缀，以及含中文、空格、引号和 shell 元字符的目录均通过；HOME 使用隔离测试目录。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`、`make check`、四平台 `make cross` 与 `make build` 通过，CLI 集成用时约 109 秒，真实 tmux 测试重新执行。已复查命令引用与相邻日志处理。原生执行于 Linux；macOS 完成交叉构建，用户设备上的最终复验待更新客户端后进行。

诊断日志回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...` 通过，CLI 集成用时约 111 秒，包含真实隔离 SSH/tmux。新增真实 SSH/PTY 用例在目录编辑器就绪后关闭连接，验证 Tab 补全显示失败类别与日志位置、日志记录 CONNECTION_FAILED，Ctrl-C 正常退出，输入路径未进入日志。单元测试覆盖默认仅记录失败、--debug 成功记录、JSON 单一响应、0600/0700 权限、1 MiB 轮转及三个备份、并发追加、符号链接拒绝、日志失败保留操作结果、超时原因及进程退出码、原始错误和 stderr 内容排除。改动区域复查后调整命令错误归一化顺序，定向竞态回归确认日志错误码与最终 JSON 响应一致；`make check`、四平台 `make cross` 和 `make build` 通过。本轮原生执行于 Linux；macOS 日志文件与终端交互仅完成交叉构建。实际用户环境中的补全失败原因仍待新日志采集，未知原因按 operation_failed 记录。

ls 缓存展示与 warning 回归（2026-11-05）：真实隔离 SSH/PTY 测试让远端请求等待文件门控，验证标准输入为 /dev/null、标准错误重定向到文件、仅标准输出为终端时，远端完成前即显示缓存及 syncing，放行后显示新增项目及 synced。本机项目刷新后同样保存缓存。真实 tmux 用例验证同名普通会话显示 [unmanaged,warning]，列表只保留一条 doctor 提示，JSON 与全局及指定项目 doctor 保留完整 warning；离线缓存及错误状态分类继续通过。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`、`make check`、`make build` 与四平台 `make cross` 通过，真实 tmux 集成测试已重新执行。原生终端验证执行于 Linux，macOS 原生显示待对应环境实测。

setup 并发向导回归（2026-11-05）：真实隔离 SSH/PTY 验证客户端与服务端共用配置目录时，读取两个无转发项目后完成连接保存；首个项目提示等待输入时，配置锁可由另一调用取得，第二个终端的 setup 同样完成保存。完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、`make build` 与四平台 `make cross` 通过。本轮原生执行于 Linux。覆盖配置锁在连接提交后释放的边界；实际用户环境的远端目录补全失败尚未复现。

tmux 查询边界回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、四平台 `make cross` 和 `make build` 通过。真实隔离 SSH/PTY 验证拒绝会话状态 API 的远端仍可完成 setup、向导创建首个项目及随后的项目刷新；setup 的会话状态为 unknown。同一环境验证 show/create/edit、override、forward add/remove、项目补全和 pull/push；sh --json 完成真实 tmux 窗口创建，省去额外 session status 请求。代码检查确认 ls 与显式 project list --status 保留状态查询，open/sh attach、save/stop 及 attachment 保留对应会话校验；省略项目名时保留当前 tmux 项目标记读取。doctor 与安装检查保留 tmux 程序依赖检查。此次查询边界用例原生执行于 Linux，macOS 原生交互范围见环境验证记录。

传输目标解析回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、四平台 `make cross` 和 `make build` 通过。真实隔离 SSH/SFTP 验证旧版远端的会话状态查询继续返回 SESSION_CONFLICT 时，客户端在无索引缓存的情况下，以裸项目名和完整 server/project 标识完成 pull/push，文件内容一致。裸名称查找跳过前序服务器的 PROJECT_NOT_FOUND，并定位正确目标；解析与传输全程使用项目定义，独立于 tmux 状态。此用例用包装程序模拟旧版状态错误，其余 API 和 SFTP 均实际执行。

会话 warning 回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、四平台 `make cross` 和 `make build` 通过。真实隔离 SSH/tmux 验证本机与远端同名普通会话显示 unmanaged 和 warning，列表返回 0、服务器保持 synced，其他项目继续展示；远端应用错误标记 error 并保留缓存。真实 PTY 验证 open 创建独立托管会话后可操作和 detach，原同名会话保持存在。tmux 回归验证 UUID 识别旧版命名、复用时保留 generation、停止仅影响托管会话；重复 UUID 查询返回 warning，停止操作保留所有会话。本轮原生执行环境为 Linux，macOS 完成交叉构建，原生 tmux 交互待对应环境实测。

终端标题回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`go vet ./...`、格式与 diff 检查、`make cross` 和 `make build` 通过。本机与远端 `open` 的真实 PTY/tmux 用例检查 OSC 2 序列，标题分别为 `tdev: local/demo` 和 `tdev: fixture/demo`。终端模拟器的标题展示及用户 shell/tmux 后续修改标题的交互待人工验证。

旧入口清理回归（2026-11-05）：完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、四平台 `make cross` 和 `make build` 通过。已有 default_server 字段可读取但被丢弃，序列化不再输出；旧字段重复和其他未知字段继续拒绝。真实 SSH/PTY 项目管理验证 setup 新配置无默认服务器字段，补全只注册转发 ID。forward 的旧保存参数返回 INVALID_ARGUMENT，数字项目名按项目解析。最终 bin/tdev 对数字项目运行保存映射与 override，真实 TCP echo 成功，Ctrl-C 后清理，项目定义和覆盖文件内容保持不变。

单文件目录目标回归：真实隔离 SSH 验证 pull 将带中文、空格和引号的远端文件下载到当前目录 ./，保留文件名与内容；已有文件拒绝覆盖返回 130，-y 确认覆盖成功。push 到已有远端目录同样保留文件名。传输单元测试覆盖显式文件名、覆盖计数、并发目标变化、非法 basename 和符号链接拒绝；原目录内容合并行为继续通过。重建后的 bin/tdev 使用实际 darwin-arm64 产物完成同形式 pull 到 ./ 的独立冒烟，文件名、SHA-256 与确认覆盖均通过；完整竞态回归、make check 和四平台构建复验通过。

最终构建产物独立冒烟（2026-11-04）：直接运行 bin/tdev，使用临时配置、临时 SSH 身份、隔离 sshd 和两个私有 tmux socket，全部通过。覆盖本机无需 setup 创建、main 默认窗口、session 项目名、sh --name --save、真实 PTY open/detach、save、show/edit、forward add/remove、UTF-8 文件 push/pull；远端覆盖 setup、create、API、真实 PTY open/detach、命名窗口和文件往返。本机与远端同名项目同时存在时，ls 正确区分位置；stop 后会话 missing。关闭隔离 sshd 后，ls 返回部分失败并保留带时间的远端缓存，本机结果正常。旧 local/project/window 用户入口返回参数错误。测试配置、身份、缓存与会话已清理；本轮未执行真实 FUSE 挂载。

2026-11-04：最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check`、`make cross` 与 `make build` 全部通过。CLI 竞态回归用时约 89 秒；四平台为 Linux/macOS 的 amd64/arm64。构建程序 version 返回 0.1.0。

- 本机项目无需 setup：创建 main 窗口、同名 session、sh --name debug --save、列表位置标识、push/pull 内容校验与 stop 通过。真实 PTY 验证本机 open、Ctrl-C 中断前台程序和 detach。
- 真实隔离 SSH 验证 shell 分段解析、写入 stdin 和 shell 特殊字符保持原值、revision 错误码。两项查询合并后实际只接受一次 SSH TCP 连接；单项写入也只接受一次。
- 模拟旧版服务端返回 0.0.3，API gate 拒绝后显示版本及升级指引，后续 project set 未被调用。旧 API 不可用时通过 shell 读取安装凭据，保留原可信公钥并升级到签名候选版本。
- ls 覆盖本机、空远端、有项目远端、--all、--server 与参数错误。真实 PTY 显示缓存和 syncing，随后输出 synced；新增项目刷新出现，离线保留两项目快照和原更新时间，恢复后再次同步。缓存文件权限为 0600。
- 裸名称优先本机；远端名称可从缓存定位，目标离线时实际配置读取失败，保持目标身份。缓存仅用于展示和发现。
- 真实 PTY 创建向导输入完整 localhost:8000，项目保存默认监听 8000，客户端保存 18000 override。edit 复用向导修改窗口名称和启动命令，revision 增加；原共享转发定义保持。
- 普通 open 未调用 SSHFS；--mount 和独立 mount 调用私有模拟后端，验证显式触发和失败路径。此用例未执行真实 FUSE 挂载。
- 本机 TCP 转发完成真实 echo 往返、端口冲突保留原监听、取消后清理。真实 tmux 验证同名未托管会话 warning，原会话保持存在。
- 原有真实 SSH/tmux、连续断线重连、签名安装/升级/回滚、Bash/zsh 补全和 UTF-8 路径编辑回归保留。客户端参数与 API 边界、移除旧用户命令的行为均有验证。

本轮原生执行环境为 Linux。macOS 新版 CLI、原生 tmux 与 SSHFS 挂载交互待对应环境实测；历史 Mac 挂载验证记录见下文。

## v0.0.3 向导与配置验收

- 发布前复验：Go 1.27.3 下完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...`、`make check` 与 `make cross VERSION=0.0.3` 通过，包含真实 SSH/tmux 及连续两次断线重连。此前该断线用例曾出现一次重试耗尽，单独复测与本轮全量复测均通过；保留其时序敏感性记录。

- 补全一键配置：签名安装脚本的 `--completion all`、`curl | sh` 形式下的真实终端确认/拒绝、本机 install 的显式与交互模式；原配置、PATH 区块、权限、符号链接和备份保留，重复运行不重复。含中文、空格、引号和 shell 元字符的二进制路径可加载，bash/zsh 启动验证通过，共享 `.profile` 保持 POSIX 语法。

- Shell 补全：Bash / zsh 脚本语法与加载验证，Bash 实际调用补全函数获得远端项目。覆盖子命令、服务器名、指定服务器的项目、SSH 别名、窗口/转发 ID；新增远端项目即时出现，离线时限时返回空结果。

- 创建服务器选择：未指定目标时先提示，支持序号、名称、非法输入重试和取消；双服务器隔离目录验证配置写入所选目标，原默认服务器保持不变。显式指定服务器跳过选择，JSON 缺少服务器时返回参数错误。
- 补全渲染：中文与 emoji 长名称、五十个候选、窄窗口与窗口缩放保持宽高边界，选中项可见，展示截断保留真实路径；过期查询结果丢弃。

- 向导输入真实 PTY：左右方向键、Home/End、Delete、中文路径编辑；远端目录唯一匹配补全、多候选与方向键选择、隐藏目录显式前缀、普通文件排除。空格、引号和 shell 元字符保持原值。Ctrl-C、外部 SIGTERM 取消后终端设置恢复，open 的创建与 tmux 接管继续通过。

- `tdev create` 顶层入口通过真实 SSH/PTY 验证，旧入口仍可用；`open` 缺失项目时确认并创建后直接进入 tmux，拒绝与 Ctrl-C 取消保留远端原状，JSON 调用拒绝交互。

- SSH 配置发现：Host 多别名、Include 通配文件、引号和等号语法、继承字段、否定模式、循环 Include；确认发现期间不执行 Match exec。
- 真实终端和隔离 SSH/tmux：已登记服务器选择、远端配置目录保留、已有项目读取、本机端口调整、直接地址连接及私有 profile 持久化。
- 首次远端缺少 tdev：向导确认后安装签名包，再读取已有项目，配置文件内容保持不变。
- 实时发现：远端窗口名称改变和新增项目立即出现在下一次 ls；open 的真实 TCP 连接使用本机 override，save 保留远端原监听端口。
- 安全边界：同名新项目 UUID 不匹配、已删除 forward ID、重复监听和非法端口被拒绝；非终端/JSON setup 使用显式参数，避免等待交互输入。
- macOS arm64：正式签名包在隔离 HOME 安装成功，真实终端自动发现测试 SSH 连接；q 退出和 SIGINT 取消均返回 130。其余四平台完成交叉构建，完整竞态测试与静态检查通过。

## v0.0.2 安装验收

- Linux：完整 `go test -race ./...`，包含真实 SSH/tmux 和签名 bootstrap、升级、回滚；`go vet`、格式检查、shell 语法检查和四平台交叉构建通过。
- 正式安装脚本生成后，内置 SHA-256 校验值、公钥和默认发布地址；篡改二进制会在执行前被拒绝。
- Linux amd64、macOS arm64：隔离 HOME 中安装成功，覆盖中文和带空格目录；设置不存在的 OpenSSL 路径仍可使用固定校验值的安装器。
- PATH：bash/zsh 启动文件可找到安装后的命令，重复设置没有重复标记或路径；已有内容、权限、符号链接和备份均有测试。shell 引号测试覆盖空格、UTF-8、引号、美元符和反引号。
- 公开 v0.0.2 分发链路：四个平台压缩包下载均返回 HTTP 200；Linux amd64 与 macOS arm64 使用 `releases/latest/download/install.sh` 完成在线一键安装及 PATH 验证，macOS 另通过在线签名升级和回滚。
- Linux arm64、macOS amd64 完成交叉构建，原生安装仍待对应硬件验证。fish 路径生成已有测试，原生 shell 执行待安装 fish 的环境验证。

## 环境与检查

Linux 构建与测试环境使用 Go 1.27.3、tmux 3.6、OpenSSH 10.2p1。
Mac 客户端为 arm64，SSHFS 3.7.5、macFUSE 5.4.0，bootstrap 使用 OpenSSL 3.6.4。

实际执行并通过：

```sh
TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 180s ./...
go vet ./...
make check
make cross
```

另补充执行 `go test -race -timeout 90s ./internal/update`，HTTPS 下载、下载暂存清理和
禁止 HTTPS 向 HTTP 重定向的新增测试通过。格式、diff 检查及源代码秘密模式扫描无异常。
四平台构建均设置 CGO_ENABLED=0；file 实际确认 Linux amd64/arm64 为静态 ELF，
darwin amd64/arm64 为对应架构 Mach-O。Linux amd64 与 Mac arm64 产物已运行，
另外两种架构为构建与格式验证，未在对应硬件执行。

## 行为验收

| 场景 | 实际结果与范围 |
| --- | --- |
| 配置解码 | 重复 key、未知字段、无效 schema、项目路径穿越、无效 UTF-8 明确拒绝 |
| 并发配置修改 | 12 个相同 revision 的更新只有一个成功；其他返回冲突，旧备份和 0600 权限正确 |
| 并发 ensure | 8 个并发调用只启动一次服务，不重复窗口或启动命令 |
| 未完成初始化 | 保留现场并报错，不重放已启动的命令 |
| 服务退出 | 窗口保留输出与退出状态，再次 ensure 不重启 |
| save | 保留声明命令与转发；排除临时窗口，纳入手工窗口及多 pane 布局 |
| shell | 临时和持久窗口行为、配置保存、会话复用通过真实 tmux 验证 |
| L/R 监听与数据 | 独立 sshd 上两种方向真实 ready 和 echo 数据往返通过 |
| 端口竞争 | 第二个连接失败，原连接继续工作，不抢占或停止已有监听 |
| 转发断线 | TCP 故障代理断开连接后重新建立，数据再次往返；取消后监听清理 |
| 初始重试次数 | attempts=0 仅一次连接；attempts=2 实际建立三次连接尝试 |
| 两次独立失联 | 真实 PTY 两次断线后恢复，健康连接重置预算；快速断线不重置预算另有单元测试 |
| 等待/连接时 Ctrl-C | always 等待和 SSH 握手挂起期间均可取消，退出码 130 |
| 认证与 host key | 身份错误和主机键变化在 always 策略下也明确退出，不无限重试 |
| 会话停止 | 断线期间 stop，恢复后退出码 5，原项目不被自动重建 |
| 终端控制 | Linux PTY 与真实 Mac 客户端 Ctrl-C 中断远端 sleep 后仍可操作，正常 detach 返回 0；PTY resize 后远端尺寸更新 |
| 传输路径与层级 | 真实 SSH push/pull，文件/目录、空目录、空格、引号、方括号和 CJK 文件名往返正确 |
| 覆盖与并发 | 用户拒绝覆盖不写入；无关文件保留；提交前检测目标变化与篡改暂存内容 |
| Mac 别名保护 | NFC/NFD 等价名称、韩文组合形式和大小写别名在传输前检测，避免覆盖 |
| SSHFS 防护 | 单元测试覆盖非空目录、其他来源、FSID 变化、多个挂载歧义和 busy；不会强制卸载 |
| Mac 真实挂载 | 命令返回后 SSHFS 独立进程继续运行；重复 mount 复用同一挂载，释放占用后正常卸载 |
| Mac busy 卸载 | 真实进程 cwd 位于挂载内时拒绝卸载，并报告 PID；拒绝后仍能正常读取文件 |
| Mac 元数据 | .DS_Store/AppleDouble 创建被阻止，com.apple.* 属性被拒绝，远端独立检查未生成附带文件 |
| 发布真实性 | 错误信任公钥、篡改 manifest、篡改二进制、版本不匹配、非法源被拒绝；bootstrap 不执行未验证候选 |
| 安装/升级/回滚 | Linux 原生二进制从 0.1.0-dev 升到 0.1.1-dev 并回退；远端更新不改变运行会话的 generation |
| Mac 无 Go 安装 | PATH 仅包含系统目录，使用显式 OpenSSL 路径完成签名 bootstrap、原地 upgrade 和 rollback |
| 回退保护 | 备份哈希、receipt 和恢复内容正确；拒绝覆盖被外部修改的安装目标 |
| HTTPS | 临时可信 CA 的隔离 TLS 发布源下载成功；降级重定向被拒绝，暂存目录清理 |

真实 SSH 测试使用隔离的临时主机键、身份、sshd 配置和故障代理。
签名测试使用临时 Ed25519 密钥和四平台构建产物。测试密钥、会话、挂载及临时数据均已清理。

## UTF-8 与 CJK

客户端项目管理已通过隔离 sshd 与真实 PTY 验证：零项目 setup 接续创建、独立创建向导、指定服务器列表、重复创建冲突、目录更新、完整定义替换、窗口和双向转发增改移除、过期 revision 拒绝。中文、emoji、空格、引号及 shell 元字符目录可正确处理；本机端口覆盖保持独立，管理过程未启动 tmux 会话。

已实际覆盖中文、日文、韩文和 emoji，包括项目目录、窗口显示名、命令输出、文件名、
文件内容、正常连接和重连后的终端输入输出。项目 ID/name 仍遵循设计的 ASCII slug schema，
不将 Unicode 显示文本混同为内部标识。

测试发现并修复两类问题：

- 无 UTF-8 locale 时 tmux 会把 CJK 和 tab 替换为下划线。机器查询显式使用 tmux -u，SSH
  子进程保留用户 locale，不再通过 LC_ALL=C 影响远端程序。
- Mac libfuse3 的文件名规范化可能造成“能列出但打不开”。当前后端不接受旧版
  norm_insensitive 选项，改用可用的 iconv UTF-8/UTF-8-MAC 模块。Mac 的 CJK 文件读取、
  新建保存和传输往返实测通过；挂载还用独立远端探测设置 utf8_verified=true。

传输不自动改写文件名的 Unicode 字节。Mac 目标对规范化等价或大小写别名保守拒绝。
混合 NFC/NFD 目录及等价重名受 Mac/SSHFS 命名规则限制，需要用户显式处理名称冲突。

## 安装状态目录迁移

安装记录与备份迁入 XDG 状态目录的验证已通过：

- 单元测试覆盖默认状态目录、自定义 XDG_STATE_HOME、相对路径回退、安装目标隔离、重复安装保持文件身份与修改时间。
- 从二进制相邻路径及旧配置备份目录迁移，覆盖安装触发、回滚触发、完整历史收据链及连续两次回滚；损坏备份使迁移停止并保留旧文件。
- 真实 SSH 与签名发布包验证远端独立 XDG 目录、旧路径收据、旧二进制缺少 API 时复用信任公钥、升级及回滚；升级前后 tmux 会话 generation 保持一致。
- `go test -race ./...`、`go vet ./...`、`gofmt -l cmd internal`、`git diff --check`、`make cross` 通过。真实 tmux 的 12 项测试使用独立 socket 和 `/dev/null` 配置通过，覆盖并发、持久 shell、布局、服务退出和会话归属。

## 安装幂等与两版回滚保留

2026-11-08：最终组合实现通过 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 240s ./...`，CLI 集成约 124 秒，包含真实隔离 SSH/tmux；`make check` 和四平台 `make cross` 通过。安装路径保持原值，收据与回滚副本使用 XDG 状态目录。

回归覆盖连续安装五个版本后仅保留前两版、相同内容重复安装保持文件身份及修改时间、下载源更新保留回滚链、缺少收据时登记现有二进制和恢复执行权限、旧路径四份历史备份迁移后裁剪为两版、连续回滚两次及边界拒绝。回滚后清理已恢复版本的备份副本；其他安装目标、无关文件和符号链接保持完整。原生执行环境为 Linux，macOS 完成交叉构建。

## 本机项目回环地址自动转发（2026-11-08）

`open local/<project>` 回归通过：`localhost`、`127.0.0.1`、`::1` 在监听端口已占用时跳过自动转发，保持无转发诊断和运行日志。筛选测试覆盖 localhost 大小写、L/R 方向、混合目标、远端项目保留全部转发以及原始定义保持完整。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，CLI 约 127 秒，真实 tmux 3.6 测试约 4 秒，使用独立 socket 和 `/dev/null` 配置。`make check` 与四平台 `make cross` 通过。原生执行环境为 Linux，IPv6 回环跳过规则已验证，实际 IPv6 数据转发与 macOS 原生执行仍沿用下列验收边界。

## 尚未完成的环境或人工验收

- `ps` 已在 Linux、OpenSSH 10.2 下验证真实 master PID、操作分配、独立转发归属和远端汇总。OpenSSH 10.3+ 的实际通道报告目前覆盖格式解析与隐私过滤夹具，原生新版本、macOS、多跳代理、大量并发连接及长时间运行的快照负载待环境实测。SSHFS 仅展示已登记 helper PID，独立传输状态与通道未知。

- 标题提醒已在 Linux tmux 3.6 及 CI 的 tmux 3.3a 验证本机和 SSH/PTY 链路；macOS 切换应用/终端标签页的真实焦点上报、实际标题渲染、真实 agent bell、嵌套 tmux及其他 tmux 版本待实测。同 session 多客户端的焦点竞争未验证，补充状态按最近一次 session 焦点事件记录。已附着客户端在首次开启 server 级 `focus-events` 后需重新附着。

- 状态迁移已在 Linux 本机与隔离 SSH 环境实测；macOS 已完成交叉构建，真实跨文件系统迁移及中断恢复待实测。历史发行版回退后通过新版安装脚本重新升级的完整流程待实测。

- Linux FUSE 挂载待实测；状态机和失败路径已有测试，真实挂载已在 Mac 验证。
- Mac 本机 tmux 会话编排待实测；local 配置、锁、revision、依赖诊断和连接 Linux tmux 已通过。
- OSC 52 对实际剪贴板的影响、鼠标滚轮与拖选、输入法组合输入、Vim 等 GUI 终端体验
  待人工验收；控制序列直通和 PTY 行为已有自动化测试。
- IPv6 转发完成语法/规范化单元验证，真实数据转发实测使用 IPv4 回环地址。
- SSH 诊断未知或本地化场景仍保守失败；未穷举所有 OpenSSH 版本、代理链和 MFA 方式。
- HTTPS 下载已在隔离 TLS 源验证。HTTP 域名映射留待后续版本。

## tmux session 命名（2026-11-08）

新建项目会话使用 `tdev-project-<name>`，名称被无匹配 UUID 的会话占用时回退到 `tdev-project-<UUID>`（UUID 去掉连字符）。scratch 使用 `tdev-scratch-<name>`，省略名称时直接生成 UUID。真实隔离 tmux 回归通过，覆盖普通同名会话共存、占用名称保护与 UUID 回退、旧项目名和旧 UUID 名称及手工改名会话的复用、重复 UUID 保护、scratch 归属与自动命名。

`go vet ./...`、`gofmt -l cmd internal`、`git diff --check`、四平台 `make cross`、`make build` 和 `go test -race ./internal/tmux` 通过。隔离 SSH/PTY 专项重跑中，项目列表与命名冲突、远端 scratch、本机 scratch、项目与 scratch 同名冲突、无需额外 session 状态查询的项目操作通过；本机项目与命名 shell 用例首次在 detach 后等待进程退出超时，单独重跑通过。

此前完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 240s ./...` 曾因断线重连用例报告稳定连接未重置重试预算、后续 SSH 连接重置而超时；断线重连专项重跑通过。后续完整复验结果见下节。

## 当前修改发布前复验（2026-11-08）

Go 1.27.3、Linux amd64、tmux 3.6 环境下，`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，CLI 集成用时 123.485 秒，真实 tmux 测试用时 4.149 秒，安装升级测试用时 4.816 秒。测试使用临时配置、独立 tmux socket 和隔离系统 OpenSSH，覆盖连续两次断线重连、本机项目与命名 shell、项目及 scratch 命名、分屏布局、回环地址自动转发、签名升级、安装状态迁移、重复安装及两版回滚保留。

`make check` 通过，包含 `go vet ./...`、`gofmt -l cmd internal`、`git diff --check` 和安装及 GitLab 构建脚本语法检查。`make cross` 完成 Linux/macOS 的 amd64/arm64 四平台构建，Go 构建信息与目标平台一致；Linux amd64 产物的 JSON version 返回 0.3.0，协议及配置 schema 均为 1。本轮保留现有源码版本，发布时需同步版本与发布说明。

本轮完整测试通过，此前断线重连与 detach 退出的偶发失败仍保留为时序敏感性记录。macOS 原生交互、真实跨文件系统状态迁移及中断恢复、历史发行版回退后使用新版安装脚本重新升级等覆盖限制，见“尚未完成的环境或人工验收”。

## 旧备份过期收据修复（2026-11-09）

回归测试覆盖旧相邻目录和配置目录的过期 receipt，分别执行重复安装、新版升级和直接回滚。校验通过的备份仍可恢复，过期 receipt 的链在边界截断，原始备份、receipt 和更早历史字节保持。负向用例覆盖格式错误、错误安装目标、备份哈希损坏及新状态目录中不匹配的 receipt，均拒绝操作并保留原文件。另行验证外部替换二进制后升级，新备份仅保存实际字节，回滚可恢复该快照。

Go 1.27.3、Linux amd64 下 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，真实隔离 SSH/PTY 集成用时 122.604 秒，tmux 用时 4.207 秒，update 用时 7.847 秒。`make check` 和 Linux/macOS amd64/arm64 四平台 `make cross` 通过。测试使用临时安装目标和配置；现有环境与人工验收边界继续适用。

## 交互 shell 启动命令（2026-11-09）

pane 启动普通 tmux shell，通过 literal `send-keys` 和独立 Enter 执行声明命令。隔离 tmux 回归覆盖单窗口与分屏、交互初始化中定义的工具、延迟初始化、引号和 shell 元字符原样传递、命令结束后继续使用 shell。布局测试同时核对实际文件写入及 pane 退出状态，避免把输入回显当作命令完成。

Go 1.27.3、Linux amd64、tmux 3.6 下最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过，隔离 SSH/PTY 集成用时 125.013 秒，tmux 用时 6.856 秒。`make check`、四平台 `make cross` 和 `make build` 通过。验证使用私有配置与 socket；macOS 原生 shell 和用户实际 nvm 配置的人工体验仍待验证。

## SSH 连接复用评估（2026-11-09）

本轮仅增加架构评估和本地 Answer Book，运行时行为保持当前实现。`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 120.146 秒、forward 1.919 秒、tmux 5.677 秒。真实 SSH/PTY 与 tmux 使用临时配置及私有 socket；覆盖现有 L/R 转发、监听冲突保护、断线恢复、取消清理及终端重连。`go vet ./...`、`gofmt -l cmd internal`、`git diff --check` 通过。仅文档修改，无平台相关代码变更，未重复交叉构建。

共享单传输尚未实现；并发冷启动的连接计数、共享映射释放、崩溃租约回收、旧代次清理、MaxSessions 耗尽、共享 SSHFS 恢复和大流量交互延迟仍待后续验收。评估依据与方案见 [SSH 连接复用评估](ssh-connection-reuse.md)。

## 本地 daemon 与 open 功能选择（2026-11-09）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 110.863 秒、daemon 2.316 秒、forward 1.993 秒、tmux 6.458 秒。测试使用临时配置、生成的 SSH 身份、隔离 OpenSSH 和私有 tmux socket。随后修改的逗号列表补全通过专项 race 测试，CLI 1.064 秒。

真实 SSH 专项核对十六个并发获取返回同一控制 socket、仅新增一条 TCP 连接；多个命令 channel 继续复用；转发另外建立连接，重复请求共享原监听。故障注入覆盖控制及转发恢复、后台转发登记的重启恢复。真实 CLI/PTY 覆盖并发冷启动幂等、热连接 completion 零新增 TCP、双窗口使用权、最后一个 shell 退出清理、活跃 shell 与转发跨 daemon restart 恢复、仅 shell 模式、显式后台转发保留、daemon 强制结束后的旧 master 清理与恢复，以及 stop 后 completion 保持 daemon 停止。

挂载受控后端验证多窗口最后释放、已有挂载保留、busy 安全失败及 warning、异常退出留下的临时挂载标记恢复。服务模式支持非交互及 JSON，已有项目仅打开 forward 时不创建 tmux session；未知功能、空列表、参数冲突及 web 在操作前失败。

首轮完整回归发现交互冷连接在网络失败后额外执行认证尝试，已改为先查询热 master、冷连接在调用终端认证一次后交给 daemon。SSHFS 依赖测试原先在 daemon 启动后改变 PATH，现显式 restart 后验证新工具路径。恢复登记表的 race 已通过复制恢复快照修复。以上场景的专项及最终完整 race 回归均通过。

`go vet ./...`、`gofmt -l cmd internal`、`git diff --check` 和 Linux/macOS amd64/arm64 四平台 `make cross` 通过。原生环境为 Linux；真实 FUSE/macOS 下的新 daemon 挂载生命周期、密码/MFA 和 GUI askpass、多跳代理、大量并发终端的 MaxSessions 边界、长时间休眠及传输性能仍待环境验收。SSHFS 在 daemon 与客户端同时异常结束后可能保留挂载，需按现有身份记录安全 unmount；忙碌时保留。web/HTTP 服务尚未实现，当前选择 web 会报告配置错误。

## daemon 与 tmux 标题提醒组合验收（2026-11-09）

合并本地连接监督、open 功能选择与 tmux 标题提醒后，`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 112.672 秒、daemon 2.325 秒、真实隔离 tmux 8.397 秒。`make check` 和 Linux/macOS amd64/arm64 四平台 `make cross` 通过。标题提醒研究保留原入口；SSH 连接研究的 journal、快照及预览迁入 `.summary-web/studies/ssh-connections/`，原始记录字节核对一致。各功能的环境与人工验收边界继续适用。

## 升级期间的 SSH 与映射生命周期（2026-11-09）

新增真实签名升级专项，在活跃 SSH/PTY、临时 L 映射和后台 R 映射共存时执行本地与远端升级、回滚，并注入断线。核对原 session ID/generation 保留、已有远端附着继续使用原进程、重连后实际远端进程与安装二进制身份一致、本地 daemon 切换到安装后的可执行文件，以及两种方向的 echo 数据往返。最后使用权释放后，临时映射清理、后台映射继续恢复。提示先于确认，`-y` 和 JSON 模式保留 stderr 提示，stdout 为单个协议响应。

失败路径覆盖签名拒绝、取消、重复相同内容升级、已停止 daemon 保持原状，以及二进制已更新而 daemon 重启失败时返回带安装结果的 PARTIAL_SUCCESS。模拟远端协议不兼容后，终端退出码为 8，提示更新本地客户端及重新 open，能力门禁阻止后续操作，原 tmux 会话与后台转发保留。

双向回归发现断线后旧远端监听占用导致 R 映射永久失败，修复为曾成功建立的 R 映射按原重连预算重试绑定；首次端口冲突的保护继续由真实 L/R 转发测试验证。测试收尾等待远端附着进程完成取消诊断后退出，解决临时目录删除与日志写入的竞争。最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 180s ./internal/cli -run '^TestUpgrade' -v` 通过，升级流程 55.46 秒、CLI 包 56.521 秒。

最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，含子测试共 240 项，CLI 169.421 秒，双向升级用例 53.95 秒。`make check`、Linux/macOS amd64/arm64 四平台 `make cross` 和 `make build` 通过。fish 未安装，对应 shell 路径子测试跳过。

版本夹具由当前源码分别构建为 0.4.1 和 0.4.2；协议不兼容使用受控程序注入。原生执行环境为 Linux amd64、Go 1.27.3、tmux 3.6，使用临时签名密钥、隔离 OpenSSH 和私有 tmux socket。真实历史发行版迁移、真实 FUSE/macOS 挂载与终端体验仍待环境验收。从缺少自动刷新逻辑的旧客户端首次升级后，需要用新客户端执行一次 `tdev daemon restart`。

## daemon、SSH 与通道快照（2026-11-09）

`tdev ps` 支持本机、已登记远端、`--server` 筛选及 JSON。真实隔离 SSH/PTY 用例验证两个配置根的 daemon、master PID、远端分配记录、活跃终端的项目与客户端 PID；停止本机 daemon 后查询远端保持停止状态，远端离线时返回 9 并保留本机结果。快照只做本地控制探测，测试确认未新增 SSH TCP 连接；CLI 的远端观测使用独立、非交互连接。

daemon 回归验证操作取消后移除登记、跨目录 socket 和任意用途拒绝、旧 daemon 的 PID 与能力提示，以及私有目录枚举、符号链接和开放权限目录跳过。格式夹具验证实际通道类型、数字状态和缓冲字节解析，排除 mux 控制与原始命令描述；旧 OpenSSH 统计不可用保持显式状态。文本渲染用例验证终端控制字符转义。使用短临时运行目录覆盖 Unix socket 路径长度边界，全部会话、身份与配置使用私有临时资源。

最终 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过，含子测试 248 项：CLI 172.516 秒、daemon 2.802 秒、真实 tmux 8.927 秒。升级、daemon restart、双向转发与连续断线重连回归一并通过。`make check`、Linux/macOS amd64/arm64 四平台 `make cross` 与 `make build` 通过。构建产物使用临时配置运行 JSON `ps --server local`，无 daemon 时返回空数组、退出 0，配置目录保持为空。fish 未安装，对应 shell 路径子测试跳过。

原生环境为 Linux amd64、Go 1.27.3、tmux 3.6、OpenSSH 10.2；实际通道查询在该 OpenSSH 版本不可用，API、终端及安装引导的 tdev 分配登记已实测。其他环境与实际通道原生验证边界见“尚未完成的环境或人工验收”。

## SSH 扩展通道类型解析（2026-11-10）

回归夹具复现旧解析器将 `session:command`、`session:shell`、`session:subsystem:sftp` 判为 `unrecognized`。修复后混合会话、mux 控制和 TCP 通道的报告可解析，保留基础类型、状态及缓冲字节，过滤 mux 控制、原始描述和自定义子系统参数。

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 176.051 秒、真实隔离 tmux 9.183 秒。`make check` 和 Linux/macOS amd64/arm64 四平台 `make cross` 通过。测试使用临时配置、生成的 SSH 身份和私有 tmux socket。原生 OpenSSH 为 10.2，扩展通道报告使用格式夹具验证；OpenSSH 10.3+ 与 macOS 原生通道查询仍待环境实测。

## 安装后处理与 tmux 配置迁移（2026-11-10）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 全部通过：CLI 207.250 秒、daemon 3.148 秒、真实 tmux 14.635 秒、updater 8.608 秒。`go vet ./...`、`gofmt -l cmd internal`、`git diff --check`、安装脚本语法检查、四平台 `make cross` 与 `make build` 通过。构建产物返回版本 0.5.0、协议及项目 schema 1，并声明 post-install-v1。

新增签名安装回归验证全新目标路径安装时迁移已有活跃 PTY；报告版本来自目标程序，实时 OSC 标题更新，pane ID、PID 与 session generation 保留。相同内容的 API 重装保持二进制 inode 并补跑迁移。未来 runtime schema 返回 PARTIAL_SUCCESS，目标二进制保留，后续 daemon hook 仍执行；显式 post-install 可重试。现有真实 SSH 升级/回滚回归增加目标 hooks 报告及远端活跃 OSC 标题断言，继续验证旧附着进程、原会话、端口映射恢复、同内容升级与 daemon 停止状态。

真实隔离 tmux 回归验证：旧版重复 hook 去重，用户 hook 和继承动作保留，索引冲突避让，迁移保留焦点及未读 bell 标记；构造 hook 已写入而版本未提交的现场后重试保持幂等，用户占用已登记索引时保留配置并报错。并发重试、两个配置根并发认领同一旧 scratch、其他配置根保护、显式旧 scratch 认领、普通 session 保留及未来 schema 保护通过。无 tmux server 时处理保持无 server 状态，损坏项目配置单独报告失败。updater 回归验证目标提交及安装锁持有期间执行处理，hook 失败后的同内容重试、回滚目标处理及回滚备份保留。

测试使用临时配置和状态根、唯一 tmux socket 与 `/dev/null` 配置；SSH 身份位于临时目录。当前工作区包含既有 SSH 通道解析修改。实现前的版本门控调研协议与原始记录保存在仓库本地 `.summary-web/evidence/runtime-upgrade-*`。

覆盖边界：签名升级夹具的不同程序版本由当前源码注入版本号构建，未来 schema 用较高标记模拟；真实历史发布包缺少 post-install 入口的回滚、后续实际 schema 逆迁移、迁移中进程强杀及不同用户状态根共享同一 tmux server 待进一步验证。macOS 原生终端、其他 tmux 版本的旧 hook 规范化输出、多客户端焦点竞争及首次开启焦点上报后的真实终端交互继续沿用前文边界。旧客户端首次升级通过新版 post-install 补跑；缺少归属的旧 scratch 需显式附着或认领。

## 服务器临时转发（2026-11-10）

`TDEV_REQUIRE_INTEGRATION=1 go test -race -timeout 300s ./...` 全部通过：CLI 209.234 秒、daemon 3.462 秒、真实隔离 tmux 14.051 秒。`make check`、Linux/macOS amd64/arm64 四平台 `make cross` 与 `make build` 通过。最终构建产物的 forward、ls、stop 帮助输出使用临时配置核对，包含 server 参数、foreground 开关和临时转发管理入口。

真实隔离 OpenSSH 与本机 TCP 用例覆盖：无项目时创建临时 L/R 转发、命令返回后持续 echo、普通 ls 与 ls --type forward 展示、批次端口冲突回收已成功的监听且保留原组、daemon restart 后恢复、按名称 stop 及随后 restart 保持已删除状态。前台用例覆盖本机与远端 SSH、超过普通非交互 timeout 后继续运行、Ctrl-C 返回 130、进程强杀后使用权回收与监听关闭；强杀清理以实际端口关闭作为完成条件。专项重复两轮通过。daemon 用例验证恢复时监听失败仍保留后台登记，显式停止后清除登记。

项目配置回归使用 edit --stdin 验证添加、修改目标并保持映射 ID、删除映射及对应客户端 override 清理；真实 SSH 项目管理和拒绝 session status 的远端夹具同步使用 edit 修改映射。参数用例拒绝缺少规则、重复监听、project 路径充当 server 及旧 add/remove 入口。服务器名称补全与既有 override ID 补全回归通过。

覆盖边界：原生执行于 Linux，测试配置、SSH 身份、状态根与 tmux socket 均隔离。macOS 验证为交叉构建，原生网络与终端行为沿用前文待验收范围。临时转发状态来自当前客户端 daemon；前台组随命令或 daemon 结束释放，后台组支持 daemon restart 恢复。

## tmux 振铃透传调研（2026-11-10）

Linux tmux 3.6、xterm-256color、临时私有 socket 与真实 PTY 共记录 18 阶段，17 项预设断言通过；分析移除 OSC 字符串后统计独立 BEL。覆盖当前及后台窗口、焦点、重复未读振铃、visual-bell 三种模式、bell-action 过滤、monitor-bell 关闭和两个普通客户端。一次写入 10 个 BEL 实测合并为每客户端 1 次；断开期间后台 BEL 保留未读状态，重新附着未补响。临时 Go overlay 在本机及隔离 SSH 的既有附着集成测试中增加独立 BEL 断言，两条链路均通过。首次 overlay 生成因标题断言次数校验提前失败，修正后通过。证据位于 .summary-web/evidence/，详见 [调研记录](tmux-bell-forwarding.md)。

macOS 原生终端提醒表现、真实 agent、嵌套 tmux、其他 tmux 版本和 control mode 实测仍待完成；control mode 排除行为由 3.6 源码确认。

完整回归 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 通过，CLI 211.422 秒、真实 tmux 包 13.483 秒；`go vet ./...`、`gofmt -l cmd internal` 和 `git diff --check` 通过。本轮仅新增研究文档与本地证据，未触及平台实现，未运行交叉构建。完整测试输出保存在 `.summary-web/evidence/bell-research-go-test.log`。

## 客户端标题调研（2026-11-11）

Linux tmux 3.6、xterm-256color、独立临时 socket、`/dev/null` 配置和真实 PTY 验证标题状态过滤。修订后 30 项断言通过，包含 122 个合成分块位置；未读数按 `0 → 1 → 2 → 1 → 0` 变化，同一窗口的 bell/activity 合并计一次，失焦当前窗口补充状态随聚焦清除，重新附着收到未读快照。`visual-bell on` 下独立 BEL 为 0，状态 OSC 仍更新。首轮 activity 对照状态残留造成 1 项失败，证据保留并在后续 bell-only 对照前关闭该监控。

本机 stdout 管道未收到标题，附着 TTY 收到标题，确认过滤需 PTY 中继。control mode 订阅收到初始及清除状态。研究解析器保持 OSC 8/52，支持 OSC 0/1/2、BEL/ST 和跨读块序列。探针与两轮结果保存在 `.summary-web/evidence/`，详见 [研究记录](tmux-client-title.md)。

覆盖边界：正式客户端过滤、SSH 加入过滤器后的端到端链路、本机 PTY 中继的 resize/信号/退出、真实终端及 macOS、其他 tmux 版本、嵌套 DCS、异常序列恢复和 silence 触发待验证。额外 control 客户端对生产焦点 hook 和会话生命周期的影响待评估。本轮保持产品代码原状。

完整回归 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 通过，CLI 212.638 秒、真实 tmux 包 13.331 秒；`go vet ./...`、`gofmt -l cmd internal` 和 `git diff --check` 通过。测试日志保存在 `.summary-web/evidence/client-title-go-test.log`。本轮仅修改研究文档与本地证据，未运行交叉构建。

## 客户端标题过滤实现验收（2026-11-11）

本机和真实隔离 OpenSSH/PTY 集成验证客户端保留 `tdev: server/project`，提醒时加 `[!]`。覆盖 runtime schema 1 向 2 迁移、普通程序 pane 标题、服务端模板改写、直接与嵌套 DCS 中的 OSC 0/1/2 拦截，以及 OSC 8、OSC 52 和独立 BEL 保留。双连接名称访问同一远端 session 时各自标题独立；服务端模板只保存项目或 scratch 逻辑名称与提醒标记。焦点进入/离开、逐窗口清除、重新附着保留未读、窗口缩放、Ctrl-C 和 tmux 内创建 scratch 后切换及返回均通过。

真实 tmux 验证原生及补充标志按窗口合并，两个待查看窗口输出两个标记。安装和升级回归检查迁移后出现的新标题输出，保留 pane、PID 与 generation；活跃旧模板迁移报告 reattach_required。高于支持值的 schema 保持原状。

终端解析测试逐个检查输入分块及单字节写入，覆盖 BEL/ST、C1、UTF-8、空标题命令、异常中断、连接重置、1 MiB 缓冲限制和非标题大字符串透传。PTY 生命周期测试验证正常退出、取消、启动失败与输出失败后终端恢复、读取停止和最终输出排空。窗口缩放使用已保存的 PTY 文件描述符执行 ioctl，保持非阻塞输入，以支持取消。

Linux tmux 3.6 的本机与 SSH 场景通过；使用临时解压的 tmux 3.3a 补跑本机标题、焦点、配置保护及迁移测试通过。macOS 原生终端展示与完整嵌套 tmux 会话的最终表现待人工验证；DCS 字节过滤已覆盖嵌套包裹。现有多客户端焦点竞争边界继续适用，双连接名称测试验证标题隔离。

完整 `TDEV_REQUIRE_INTEGRATION=1 go test -race -count=1 -timeout 300s ./...` 通过，CLI 214.793 秒、真实 tmux 包 13.384 秒。最终 PTY 非阻塞 resize 调整后的 terminal 与本机/SSH 定向竞态回归通过；`make check`、Linux/macOS amd64/arm64 四平台 `make cross`、10 秒分块模糊测试通过。验证日志保存在本地 `.summary-web/evidence/title-implementation-*.log`。

## README 与指南整理（2026-11-16）

README 从 395 行整理为 154 行，补充项目亮点、快速开始和文档导航，详细操作与机器接口分别移至 `docs/usage.md`、`docs/api.md`。30 个本地链接及章节锚点检查通过，三份文档的 Gitleaks v8.30.1 扫描无命中。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过，CLI 231.243 秒，真实隔离 tmux 14.328 秒；另以 `go test -race -count=1 ./internal/tmux` 复跑真实 tmux，13.402 秒通过。`go vet ./...`、`gofmt -l cmd internal`、`git diff --check` 通过。修改范围为文档，沿用现有平台验收边界，未运行交叉构建及 macOS 原生交互验收。

## Warp 文件树调研验证（2026-11-16）

5 个 Warp 官方页面的来源快照与源码审阅记录已保留。Linux tmux 3.6 下
`go test -race ./internal/cli -run '^TestAlertTitlesThroughAttach$/^local$' -count=1 -v`
通过，使用独立临时 socket、配置与真实 PTY，覆盖原有本机附着标题与终端行为。

本轮为文档调研，产品代码未变，未执行全套测试或交叉构建。Warp GUI、SSH extension
握手、自定义 Added commands、OSC 7、真实 SSHFS 文件树、目录跟随及多 pane/重连行为
仍需人工验收。本机 tmux 回归通过仅提供已有附着行为的证据。方案见
[Warp 目录同步调研](warp-directory-integration.md)。

## Web 域名默认后缀

在 Linux 上，Web 集成验证短主机名默认展开为 `*.tdev.localhost`、自定义后缀、
已有完整 `*.localhost` 域名、展开后的同名冲突、配置 include 写回，以及
`show`、手动打开、自动启动和已停用路由列表。真实 OpenSSH 集成覆盖客户端为远端
项目展开域名并代理 HTTP 请求。HTTP 集成直接向回环代理发送 Host，浏览器解析和
自定义 DNS 配置留待实际客户端验证。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过。补充远端短主机名和 `show`
断言后，Web 与 HTTP 客户端专项通过。使用独立 socket 的真实 tmux 3.6 竞态复测通过
（13.679 秒）。`go vet ./...`、`gofmt -l cmd internal` 和 `git diff --check` 通过。
`make cross` 在临时目录通过 Linux、macOS 的 amd64 和 arm64 构建，macOS 覆盖限于交叉构建。

## Web HTTPS 入口与上游

回环集成通过独立端口访问 HTTP 和 HTTPS，校验代理自签证书的域名及签名、
`X-Forwarded-Proto`、HTTP 请求误入 TLS 端口的处理，以及关闭最后一条路由后的
双端口释放。HTTPS 端口被占用时，已绑定的 HTTP 端口释放且路由登记未生效。
配置测试覆盖自定义 HTTPS 端口、非法值、重复端口以及 HTTP 占用默认 HTTPS 端口时的回退。

四种 `ws` / `wss` 入口与上游组合均通过真实帧往返和停止路由后的连接关闭验证。
真实 OpenSSH 集成验证远端 HTTPS 上游、SNI、离线恢复和重复打开。浏览器证书信任
界面与系统 DNS 解析留待客户端验收。

独立 socket 的真实 tmux 3.6 竞态测试通过（13.322 秒）。`go vet ./...`、
`gofmt -l cmd internal` 和 `git diff --check` 通过。`make cross` 通过 Linux、macOS 的
amd64 和 arm64 构建，macOS 覆盖限于交叉构建。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过。

## Web 代理默认端口调整

使用临时配置和新构建的 CLI，通过实际 HTTP 和 HTTPS 请求验证缺省地址分别监听
24880 和 24881。客户端配置测试验证显式旧 HTTP 端口和自定义 HTTPS 端口优先，
并覆盖 HTTP 使用 24881 时自动选用 HTTPS 24880 的行为。独立 socket 的真实 tmux
3.6 竞态测试通过（13.480 秒）。`go vet ./...`、`gofmt -l cmd internal` 和
`git diff --check` 通过。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过。

## Web 配置向导

真实 PTY 通过三轮专项测试。客户端向导校验 HTTP 和 HTTPS 端口冲突，将域名后缀
和端口写回 `client.include` 原文件。项目向导通过选择菜单新增路由，并通过显式
`local/demo` 编辑路由。验证了主机名与 IPv6 上游、HTTP 和 HTTPS、自动启动以及
其他项目字段保留。无交互终端的调用返回配置错误。

真实 OpenSSH 和 PTY 验证远端项目路由写入项目所在机器。项目在确认前被其他操作
修改时，旧 revision 被拒绝，新配置和无冲突的重试均保存成功。独立 socket 的真实
tmux 3.6 竞态测试通过（13.571 秒）。`go vet ./...`、`gofmt -l cmd internal` 和
`git diff --check` 通过。`make cross` 通过 Linux、macOS 的 amd64 和 arm64 构建。
PTY 与 OpenSSH 交互测试覆盖 Linux。

最终版本的 `TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过。

## Web 路由删除

真实 PTY 连续三轮验证删除确认。直接回车取消后保留路由和 revision，确认后只删除
选中路由，保留其余路由和项目字段。删除最后一条路由后，项目可正常读取。
独立 socket 的真实 tmux 3.6 竞态测试通过（13.919 秒）。`go vet ./...`、
`gofmt -l cmd internal` 和 `git diff --check` 通过。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过。

## 独立连接与 daemon refresh

Linux 上使用隔离 OpenSSH 和私有 tmux 3.6 socket 验证 daemon 停止后，
`open --no-daemon` 仍可附着会话并建立项目 TCP 转发，detach 后释放监听。
`forward --no-daemon` 通过真实 SSH 转发数据，Ctrl-C 退出后监听关闭，
daemon 保持停止。独立 Web 模式通过本地 HTTP 上游验证数据转发，
退出时释放 HTTP 和 HTTPS 监听。

在 SSH 故障导致临时 TCP 转发和 Web 隧道进入 failed 后，验证 refresh 增加
新的重试机会，恢复实际 TCP 和 HTTP 流量，保留 daemon PID 与转发组名。
`ls` 对失败项显示刷新提示。另测本机 TCP 端口冲突解除后恢复，健康的转发
继续提供服务。独立 SSHFS 及 macOS 原生行为未在本轮执行。

`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 通过，CLI 用时 253.270 秒，
真实 tmux 包用时 21.238 秒。独立模式和刷新专项、`make check` 及 Linux/macOS
四平台 `make cross` 通过。

扩展独立模式后，真实 OpenSSH 验证远端 setup、项目创建与编辑、配置查询、
映射列表及双向 SFTP。测试在开始前移除隔离实例的空运行目录，调用结束后
目录仍不存在。映射视图在远端会话查询失败的夹具上仍可读取声明并显示
`configured`。使用签名版本验证本机与远端升级、回滚及 post-install，
钩子报告跳过 daemon 刷新，保留原 daemon PID、真实 tmux 会话及双向转发。
专项竞态测试、`make check` 和 Linux/macOS 四平台 `make cross` 通过。
`TDEV_REQUIRE_INTEGRATION=1 go test -race ./...` 全部通过，CLI 用时
270.112 秒，真实 tmux 包用时 19.297 秒。
macOS 原生执行与本轮 SSHFS 挂载未覆盖。

### SSH 隧道速率与文件完整性

Linux 隔离环境使用真实 OpenSSH、临时身份、私有 daemon 和回环端口。
`TestTunnelFileTraffic` 通过共享 SSH 连接上的 Web、`-L`、`-R` 分别上传
1 MiB 文件至测试服务，再下载并比对 SHA-256，三条路径全部一致。
分开读取 PUT 和 GET 的计数，验证 `-R` 的上传与下载均按本机方向呈现。
HTTP 请求头和响应头计入隧道流量。

`TestTrafficWatchHalfClose` 运行真实 CLI 的 `--json traffic --watch`，
先观察空闲速率，再发送 1,146,880 字节并半关闭写端。服务端收到 EOF 后
回传全部数据。上传和下载分别在相应窗口显示正速率，累计字节数精确匹配。
本轮覆盖真实 tmux 会话与手动窗口，macOS 仅交叉编译。吞吐上限及中继的
CPU 开销未做基准测试。

全量 `TDEV_REQUIRE_INTEGRATION=1 go test -race ./...`、`go vet ./...`、
`gofmt -l cmd internal`、`git diff --check` 及四平台 `make cross` 通过。
