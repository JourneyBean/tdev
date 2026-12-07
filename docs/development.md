# 开发记录与实现取舍

## SSH 密码认证与连接复用

交互式 setup 和 open 由系统 OpenSSH 完成首次认证，再把已认证的 master 交给本地 daemon。首次安装上传和常规 SCP 通过该 socket 建立 SFTP channel。项目 TCP 和 Web 监听通过同一 master 的 forward/cancel 控制请求管理。daemon 为每代连接提供状态变更信号，后台转发在认证失败时停在 unauthorized，等待前台认证后重建自己的监听。网络故障继续使用既有重连预算。OpenSSH 密码由终端读取，客户端与 daemon 保存连接配置和资源登记。

## 开发构建版本

当前基础版本为 0.11.0，源码默认值与 Makefile 同步，变更见 [v0.11.0 发布说明](releases/v0.11.0.md)。

Makefile 保留 VERSION 作为发布基础版本，普通 build/cross 在 make 启动时计算一次 BUILD_VERSION，
通过现有 ldflags 注入 CLI。开发版本使用 `<基础版本>-git.<12 位提交哈希>[.dirty]`，
匹配基础版本 tag 的干净提交使用正式版本；源码归档缺少提交信息时使用 `-dev.unknown`。
dirty 检查包含暂存、未暂存和未忽略的新文件，忽略 bin/dist 构建产物。
dirty 标记用于识别存在未提交修改，同一提交的不同未提交内容可能显示相同版本。
四平台交叉构建共享一次计算结果；打包期间应保持源码不变。
release 目标及其 cross 依赖使用显式基础版本，与现有签名 manifest 和 CI 版本校验保持一致。
构建仅输出二进制，双端部署与迁移由开发者手动执行。

## 项目向导创建目录

create、edit、setup 和 open 缺失项目时复用目录确认流程。远端 shell 成功返回缺失标记后，向导询问是否创建目录，默认选择否；拒绝后重新输入路径，Ctrl-C 取消向导。确认后通过现有 OpenSSH 传输（本机项目使用本机 shell）执行 `mkdir -p`，再次解析物理路径后继续配置。路径统一校验和 shell 引用，支持 `~/`、空格、引号及 Unicode。

目录创建立即生效，提示明确说明后续取消向导仍保留目录；项目配置在最终保存确认后写入。已有文件、失效符号链接及传输失败沿用错误处理。非交互命令遇到缺失目录返回配置错误，保持 JSON 和自动化调用的非交互行为。

## 本地 daemon 与功能选择

tmux 停止最后一个会话后，旧版服务退出期间可能成功返回空会话列表，Status 将其识别为 missing；非零退出的传输和权限错误保持原处理。

本地 daemon 通过私有 Unix socket 管理控制连接、后台转发及 SSHFS 启动。API、completion、交互终端、项目 TCP 转发、Web 隧道和 SCP 共享控制 master。具名临时 TCP 转发与 SSHFS 使用独立传输。daemon 生命周期锁、逐目标获取锁及独立代次 socket 协调多进程和重连。首次交互认证在调用终端完成，后台使用 BatchMode。

默认 open 的附属资源随 shell 退出释放；多个窗口共享使用权，最后一个退出才清理临时资源。显式服务模式 `open --only forward/sshfs` 后台保留。存续请求断开会回收异常退出客户端的使用权；挂载沿用身份核对与安全卸载。daemon restart 恢复后台转发和活跃 open 的使用权；stop 保持停止，start 恢复。Web 代理与隧道独立后台保留，按 HTTP 策略重连。行为、隐私边界及运维细节见 [本地 daemon 与 SSH 连接管理](ssh-connection-reuse.md)。

`open --no-daemon` 和 `forward --no-daemon` 使用进程持有的独立 SSH master 与监听器。
项目 Web 使用该进程持有的回环 HTTP/HTTPS 代理；独立 SSHFS 沿用挂载登记和显式卸载。
用户命令的 `--no-daemon` 统一在参数解析后切换传输方式。项目解析、补全和远端
API 使用直接 OpenSSH；SFTP 和 SSHFS 复用各自的独立传输。列表在独立模式下跳过
控制 socket，专用映射视图直接读取项目定义。常规列表保留项目和会话查询。

独立安装、升级、回滚和 post-install 将模式传给执行钩子的目标程序。远端
API 以 `binary-no-daemon-v1` 门禁识别支持版本。目标程序报告 skipped 的
daemon-refresh，并继续执行其余钩子。未识别选项的目标程序沿用安装后的
部分成功处理，保留二进制更新结果。

`daemon refresh` 通过当前控制 socket 发起重试，按单条失败的 TCP 映射和 Web 路由
重建工作任务。映射保留原使用权与恢复登记，Web 保留监听器、主机名和证书。
刷新返回已发起的重试数，任务继续按各自的重连策略运行。

`upgrade` 及其回滚在确认和替换前向 stderr 提示映射可能短暂中断，并给出自动重连与重新 open 的恢复方式；`--json` 的 stdout 保留单个协议响应，`-y` 保留升级提示。本地原位替换成功后使用目标二进制刷新当前配置根的运行中 daemon，后台转发从登记恢复，活跃 open 重新持有使用权并附着原会话。刷新在生命周期锁内检查运行状态，与 stop 串行化；已停止的 daemon、相同内容的重复升级、签名失败和取消操作保留原运行状态。更新其他目标路径时，由该安装实例自行管理 daemon。二进制已提交而 daemon 刷新失败时返回 PARTIAL_SUCCESS，保留安装收据并提示手动 restart。

远端升级保留现有 SSH master 和附着进程，后续 API 与重新附着从安装路径执行新程序。断线后先经过能力门禁，再核对原 session ID/generation；协议不兼容时退出并提示安装兼容的本地或远端版本、重新 open。已有本地客户端进程继续运行原代码；其他配置根的 daemon 由各自客户端显式 restart。

已成功建立过的 R 映射在断线重连时，旧远端 SSH 连接可能仍占用监听端口。此时 remote port forwarding failed 按原转发重连预算继续等待；首次创建的端口冲突仍立即失败。恢复过程通过新连接重新绑定，保留其他使用者的监听。

v0.5.0 汇总本地连接监督、open 功能选择、tmux 标题提醒、升级连接恢复与 ps 快照。源码默认值与 Makefile 统一为 0.5.0，机器协议与配置 schema 保持为 1，新增 ps-v1 能力，沿用现有安装签名公钥。GitHub/GitLab 的完整竞态测试超时统一为 300 秒，覆盖新增的真实签名升级与双向映射恢复用例。

## daemon、连接与通道快照

`ps` 默认汇总本机和已登记远端，支持 `--server` 与 `--json`；远端通过 `ps-v1` 能力门禁及 `api ps` 查询当前登录用户的运行目录。枚举全部配置根对应的私有、属主匹配的 Unix socket，跳过符号链接和开放权限目录，保留旧 daemon 的 PID 并提示 restart。查询使用独立 BatchMode SSH，保持已停止 daemon 的状态，避免将自身登记为持久连接。并发与单次探测均有上限，部分失败返回 9，完整快照放入 error.details；文本仍输出成功机器的结果。

daemon 的 inspect 快照关联控制 master、转发组的当前 socket、挂载记录与操作分配。控制连接获取锁被占用时报告 connecting，避免等待慢网络；资源锁仅用于复制状态，本地 OpenSSH 探测在锁外完成。`ssh -O check` 提供 master PID 与存活信息，表示本地 master 正在运行，远端故障仍可能处于 keepalive 检测窗口。`ssh -O channels` 解析实际通道的 ID、类型、状态及缓冲字节，排除本地 mux 控制通道并丢弃原始描述，避免采集应用命令。未知输出或旧 OpenSSH 明确标记统计不可用。

API、终端附着和安装引导分别登记用途、项目名、客户端 PID 与开始时间；分配只保存在内存，通过已确认的 Unix HTTP 存续请求维持，正常结束、取消或客户端退出时释放。分配 ID 独立于 SSH wire channel ID，实际通道不支持时仍可展示 tdev 使用者。登记连接失败沿用可重试的传输错误分类，兼容旧 daemon 的未知操作响应。转发与 SSHFS 的 owners/durable 表示资源使用权；本机转发没有 SSH 通道，SSHFS 仅展示已登记的 helper PID，实际独立传输状态与通道未知。独立 scp 及其他程序的 SSH 连接保持各自生命周期，快照只汇总 tdev daemon 管理的资源。

通道类型兼容 OpenSSH 的 `session:command`、`session:shell` 和 `session:subsystem:<name>` 扩展形式，统一保存基础类型 `session`。扩展后缀可能包含自定义子系统参数，解析时直接丢弃。旧解析器拒绝冒号，导致活跃会话使整组通道显示 `unrecognized`；空闲 master 的空报告仍可解析。

## GitHub CI 与发布

GitHub Actions 在 main 推送、PR 及版本标签事件中运行静态检查和真实 SSH/tmux 竞态测试。发布任务仅接受稳定版本标签，核对源码、构建版本和发布说明，并按测试记录的提交 SHA 构建。workflow_dispatch 可指定已有标签，发布逻辑保存在 workflow 中，支持补发早于流水线的版本提交。

测试任务使用与 GitLab 相同的 Go Bookworm 容器，在独立普通用户下执行，并显式使用 C.UTF-8 locale。隔离 Runner 的交互 shell 配置及 tmux 版本差异，保留完整真实 SSH、PTY、CJK 和连续断线测试。

私有 SSH 夹具通过 SetEnv 固定 UTF-8 locale，在隔离 HOME 中提供 Bash/Zsh 启动文件和短提示符，Bash 登录 shell 显式加载 .bashrc。客户端进程的 HOME 隔离与 SSH 服务器的登录环境分别验证，避免依赖宿主用户的启动文件。

终端文本断言忽略 ANSI 显示控制码；tmux 用光标定位替代换行时，通过 VT 渲染后的完整行验证输出，排除命令回显和前缀误匹配。OSC 标题仍按原始字节验证。补发已有 v0.3.0 时，Go test overlay 使用 workflow 提交中的兼容终端夹具；v0.6.0 使用兼容 tmux 3.3a 的服务退出与分屏夹具，直接验证已退出、输出保留及启动计数。生产源码及发布构建仍取原标签的提交。测试提交 SHA 通过限定当前工作区的 safe.directory 读取，读取失败时立即终止。

发布公开后调用独立的只读验证 workflow，通过匿名版本下载地址校验全部附件及 Linux 在线安装。验证 workflow 支持手动输入已有标签，供网络问题恢复后单独重验。

签名使用 Actions Secret 中的既有 PKCS8 Ed25519 密钥，先核对仓库公钥，再生成四平台签名包；临时密钥按步骤清理。发布前验证签名、摘要及安装脚本，固定上传 14 个文件，全部上传成功后公开草稿。测试任务只读，发布任务单独授予 contents: write；同一标签的执行串行化。现有 Release 保持原样，失败草稿由维护者检查后处理。配置步骤见 [GitHub Actions 发布](github-release.md)。

## v0.7.0 版本

源码、Makefile 和 README 统一为 0.7.0。增加项目向导目录创建确认和客户端标题过滤，本机附着通过独立 PTY 中继，远端继续使用系统 OpenSSH。机器协议与项目配置 schema 保持为 1，tmux runtime schema 升至 2，沿用现有签名公钥。

升级本机与远端后，按 post-install 报告重新附着。schema 2 会话保留在 tmux 中；回滚至 v0.6.0 后，旧程序拒绝重新附着。恢复使用支持 schema 2 的版本并重新 open，保留原 pane 与进程；自动逆迁移留待后续实现。升级顺序及覆盖边界见 [v0.7.0 发布说明](releases/v0.7.0.md)与[验收记录](acceptance.md)。

## v0.6.0 版本

默认构建与源码版本统一为 0.6.0。增加目标程序 post-install hooks、运行中 tmux 配置迁移和服务器临时转发。`forward` 的位置参数改为服务器，默认后台运行，`--foreground` 保持前台使用权；项目预设通过 `open --only forward` 启动，映射增删改统一使用 `edit`，原 `forward add/remove` 入口移除。该命令兼容性变化随 0.6 次版本发布。

机器协议与项目配置 schema 保持为 1，新增 post-install-v1 能力；tmux 运行配置独立使用 schema 1。沿用现有安装签名公钥。旧客户端首次升级后需手动补跑新版 `post-install`，远端使用 `--remote <服务器>`。具体升级步骤见 [v0.6.0 发布说明](releases/v0.6.0.md)。

## v0.4.1 版本

默认构建与源码版本统一为 0.4.1。本次补丁修复旧备份过期收据阻断升级与回滚的问题，pane 启动命令改为在交互 shell 初始化后执行，`ls` 文本将未运行项目显示为 `inactive`。机器协议、配置 schema 均保持为 1，沿用现有安装签名公钥。具体行为见下文对应章节。

## v0.4.0 版本

默认构建与源码版本统一为 0.4.0。安装状态迁入 XDG 状态目录，重复安装相同内容保留目标文件与回滚链，每个安装目标保留当前版本之前的两个版本。旧收据及完整备份链在安装或回滚时校验迁移；回退到仅支持旧收据路径的历史版本后，使用新版安装脚本再次升级。

新建项目会话使用 `tdev-project-<name>`，旧会话继续按 UUID 识别复用。打开本机项目时跳过目标为回环地址的自动转发；scratch 列表每个会话显示一行。机器协议、配置 schema 均保持为 1，安装签名公钥沿用现有版本。发布通过现有 GitHub Actions 完成真实 SSH/tmux 验收、四平台签名构建及公开下载验证。

## v0.3.0 版本

默认构建与源码版本统一为 0.3.0。本次次版本更新包含 pane 分屏保存与恢复、ls 六列表格及 doctor 自然语言诊断。机器协议和配置 schema 仍为 1；分屏配置通过 pane-layout-v1 协商兼容性，安装签名公钥沿用现有版本。

## doctor 自然语言诊断

`doctor` 的默认输出先概括本次检查是否有提示，再以自然语言解释依赖缺失、服务器刷新失败、会话状态及客户端覆盖配置错误，并给出影响和下一步操作。会话 missing 表示尚未启动；sshfs 缺失提示挂载功能所需条件。同名未托管会话、重复项目标记和会话改名分别解释，未知 warning 保留原始原因。离线项目只说明缓存保留情况，当前状态由成功刷新的结果解释。指定项目的建议命令使用完整服务器及项目名称。

诊断使用现有检查数据进行规则归纳；`--json` 和 `api doctor` 继续输出机器数据。依赖路径、配置根和项目原始字段供 JSON 调用方读取。

## ls 表格展示

`ls` 文本输出将项目会话的 `missing` 状态显示为 `inactive`，表示项目尚未启动或已停止。JSON、服务端状态与缓存继续使用 `missing`，兼容现有机器接口和旧服务端。

`ls` 的文本输出使用 SERVER、NAME、TYPE、STATUS、DIR、FORWARDS 六列总表，服务器与项目名称分别展示。列宽使用终端显示单元计算，支持中文名称对齐；FORWARDS 显示 `监听地址:端口 -> 目标地址:端口`，R 方向使用 `<-`；IPv6 地址保留方括号，省略配置中的映射 ID。第一条转发与项目同行，后续转发在 FORWARDS 列下方排列，无映射显示 —；scratch 每个会话显示一行。空服务器保留创建提示，服务器错误和缓存时间放在表格下方。缓存刷新与最终输出共用渲染器，管道保留完整路径，JSON 协议沿用现有结构。

## 本机项目自动转发

`open local/<project>` 按生效配置中的服务目标地址筛选自动转发，跳过 `localhost`（大小写不敏感）、`127.0.0.1` 和 `::1`，L/R 方向均适用。其他地址保留自动转发；全部跳过时直接附着会话，省去监听器与转发日志。筛选仅作用于 `open`，保存的项目定义、客户端覆盖和显式 `forward` 命令保持原有语义；远端项目继续启动全部生效转发。

## pane 分屏布局

项目窗口新增可选 `layout` 树。`horizontal` 按左右排列，`vertical` 按上下排列，可嵌套；叶节点保存稳定 pane ID、目录及显式启动命令，`weight` 保存同级空间比例。原单 pane 窗口的 directory/command 格式继续有效。layout 窗口的启动命令放在叶节点；目录相对项目根目录解析。布局深度限制为 16，叶节点 ID 在窗口内唯一。

ensure 先检查全部目录，再按树建立分屏并标记 pane 身份。pane 使用 tmux 的默认 shell 和启动配置，通过 `send-keys -l` 输入已声明命令，再单独发送 Enter；交互 shell 初始化后执行命令，命令结束后继续保留 shell。显式 `exit` 结束 shell 时保留 pane 输出与退出状态。命令只在新建会话时执行；初始化失败保留 incomplete 会话，重复 open 沿用已有会话。

save 读取 tmux window_layout 与 pane 当前目录，两次快照比较后按 revision 写入。保存方向、嵌套结构、比例和手动新增 pane；启动命令按 pane ID 从原定义保留，新增 pane 保存为空 shell。持久标记继续按窗口生效。普通单 pane 窗口保存为简洁的 dir/command；分屏保存为 row/column。pane 标记在配置提交后更新，失败返回 PARTIAL_SUCCESS。旧版单 pane 会话首次保存时补齐标记；旧版服务窗口已被手动分屏且缺少标记时，需先为原服务 pane 设置 @tdev_pane_id 为窗口 ID，再保存。

API 增加 `pane-layout-v1`，携带 layout 的远端写入先协商该能力。配置 schema 仍为 1；使用分屏定义的机器与编辑配置的客户端需使用支持该能力的版本。交互窗口编辑保留已有布局，pane 配置通过 `edit --stdin` 修改；也可在 tmux 手动分屏后 save。分屏尺寸受 tmux 窗口可用空间限制，比例按整数单元格近似恢复。

## v0.2.1 发布

默认构建版本与源码版本更新为 0.2.1，使用新 tag 发布已合入 main 的 GitLab CI 与连续 SSH 重连测试修复。连续断线测试为附着查询与稳定计时留出时间，检查两次恢复后的输出与重试计数。机器协议、配置 schema 和安装信任公钥沿用现有版本。

## scratch 临时会话

恢复入口统一为 open，scratch 用户命令仅保留创建。open 的解析在现有项目解析器中按需纳入 scratch；其他项目操作保持项目范围。裸名称先查本机，再查包含项目和 scratch 的服务器缓存，最后查询远端实际定义与会话。缓存仅用于定位，进入前重新读取项目与 scratch；同一目标同名返回冲突，已知缓存 scratch 结束后返回缺失，未知名称沿用项目创建向导。scratch 附着跳过项目转发与挂载，--mount 返回参数错误。open 的名称补全包含 scratch，ls 每个 scratch 会话显示一行。

`scratch` 使用独立 `@tdev_scratch_name`、`@tdev_scratch_directory` 和 generation 标记，创建与标记在同一 tmux 命令队列中完成，标记显式指定新会话目标，保留调用方的 tmux 上下文。逻辑名称独立于项目名称，实际 tmux 名称为 `tdev-scratch-<name>`，未指定名称时直接生成 UUID 作为逻辑名称；同名普通会话保持原状，实际名称占用时报冲突。配置根内的 scratch-session 锁串行化同名创建，tmux 的名称唯一约束处理跨配置根竞争。会话不携带项目 UUID，项目配置和 save 继续只管理项目会话。

临时会话复用现有 OpenSSH 终端附着、客户端就绪检测及重连预算，按 session ID 与 generation 校验原会话。本机 tmux 内使用 switch-client 进入临时会话。机器 API 保持非交互，通过新增 scratch-v1 能力检查；JSON scratch 用户入口创建后返回，终端入口执行附着。

ls 缓存新增 scratches 字段，保留 projects 的既有结构。展示阶段应用类型筛选，缓存保留完整发现结果；离线保留上次成功刷新数据。旧服务器缺少 scratch-v1 时仍刷新项目，并通过 scratch_warning 提示升级；其 scratch 列表为空。

## v0.2.0 版本与兼容性

GitLab CI 按 test/build/release 分阶段执行，受保护的稳定版本 tag 触发签名及发布。签名密钥通过 Protected File 变量提供，临时复制至仓库之外并核对 docs/release.pub。构建检查 tag、Makefile、源码版本和发布说明一致；发布前再次验证签名及产物摘要。Generic Package Registry 保存固定清单的 14 个文件，文件就绪后通过 CI_JOB_TOKEN 创建 Release 和永久下载链接。已有相同包文件可复用，内容冲突和已有 Release 保留原样；resource group 串行化发布。API 错误只报告操作和状态，下载重定向移除 job token。

安装包生成器接受成对的版本下载目录和升级目录，通过模板引用写入脚本；默认值保留 GitHub 来源。GitLab 构建内置当前项目的 tag 下载目录及 latest Release 升级目录，安装后凭据记录后者。显式 release-url 保留覆盖行为；URL 限制沿用 HTTPS 且无凭据、查询和 fragment。在线 GitLab 安装要求匿名可读，私有项目使用外部认证下载后的离线安装路径。

默认构建版本与源码运行版本统一为 0.2.0。协议版本、配置 schema 和 capability 要求沿用现有定义；兼容性继续按能力检查。历史发布说明与升级回滚测试中的固定版本保留原值。当前发布说明汇总诊断日志与 zsh 目录补全修复。

## v0.1.0 项目入口与 API

远端目录补全将完整枚举脚本引用为单个参数，通过 sh -c 执行。OpenSSH 仍使用账户登录 shell 解析外层命令，内部通配符和循环遵循 POSIX sh 语义；zsh 的 NOMATCH 设置不会中断没有隐藏目录或空目录的查询。路径中的引号、空格和 shell 元字符继续通过两层参数引用保持原值，HOME 在远端 sh 中展开。该修复位于客户端生成的命令中，更新客户端即可生效。

诊断日志统一写入当前配置根下的 logs/diagnostics.jsonl，默认只记录失败，--debug 增加成功命令与 SSH/API 批次耗时。记录包含 UTC 时间、PID、固定命令路径或操作名、服务器名称、耗时、协议错误码、已知原因类别和可用的进程退出码。分类从内存中的错误文本提取固定标签，原始错误、命令参数、stdin、环境变量及远端输出保持在日志之外；未知原因记为 operation_failed。shell 请求在上下文到期时优先保留 deadline_exceeded，避免进程被终止后只剩 signal 错误。目录补全在当前查询失败时显示类别与日志位置，过期结果继续丢弃。

日志使用配置根内独立内核锁串行追加和轮转，每次写入的锁等待预算为 250 ms，独立于操作取消上下文。目录权限 0700、文件 0600，拒绝符号链接日志目标及开放权限的现有日志文件；单文件 1 MiB，保留三个备份。写入错误保持原命令退出码与 JSON 协议，交互向导及人类可读命令输出提示日志不可用。已有 forward 进程专用诊断文件继续使用原生命周期。

ls 依据标准输出是否为终端启用原地刷新，先显示本机与远端缓存，再启动并发查询；标准输入与标准错误的重定向独立于此判断。刷新阶段与最终输出共用列表格式，warning 合并进项目状态列，末尾统一提示 doctor。JSON 保留完整 warning 与 override_error；doctor 汇总项目诊断，指定项目时展示对应诊断与依赖信息。管道与 JSON 输出一次最终结果。

setup 的客户端配置锁仅覆盖重新读取、冲突检查和连接配置写入；保存后立即释放，再执行缓存更新与首个项目向导。多个终端可同时停留在项目输入界面，后续 setup 可独立保存连接。

会话状态通过一次 `list-sessions` 读取 UUID、名称和初始化标记，按 UUID 确认归属。旧版命名及手工改名的托管会话直接复用，名称差异返回 `session.warning`；`tdev-project-<name>` 被无匹配 UUID 的会话占用时返回 `unmanaged` 和 warning，`open` 创建独立的 `tdev-project-<UUID>` 托管会话（UUID 去掉连字符），原会话保留。普通会话使用项目逻辑名称时与项目独立。重复 UUID 返回 warning，接管和停止操作返回 `SESSION_UNMANAGED`。`ls` 保持各项目与服务器的刷新结果，warning 展示在项目状态标签中；应用错误状态为 `error`，连接失败为 `unreachable`，协议不兼容为 `upgrade-required`。

setup 的初次项目发现与首个项目创建后的刷新仅读取项目定义，返回及缓存的会话状态为 unknown，由 ls 刷新实际状态。sh 创建窗口后，仅在接下来需要 attach 时额外读取会话状态；JSON 输出与本机 tmux 内窗口切换直接使用创建结果。显式指定项目的配置、转发、传输、挂载与补全操作独立于 tmux 状态；省略项目名时读取当前会话的项目标记用于定位目标。doctor 和安装前检查保留 tmux 程序依赖检查。

交互附着由客户端统一生成 OSC 2 标题 `tdev: server/project`，本机连接名称为 local；有提醒时加 `[!]`。服务端只传项目或 scratch 的逻辑名称与窗口提醒标记，客户端过滤后生成完整标题。连接名称保存在客户端，标准输出重定向时跳过标题生成。详见 [终端标题](tmux-client-title.md)。

默认服务器字段已从运行配置和 setup 选择逻辑移除；已有文件的 default_server 仅在解码时丢弃，setup 重写配置时移除该字段，其他未知字段继续严格拒绝。服务器顺序统一按名称排列，本机项目优先规则保持一致。窗口 ID 的旧补全分支已删除。forward 按 server 运行显式临时映射，项目映射统一由 edit 修改，客户端偏好由 override 保存。旧保存参数及把数字参数解释为端口的简写已移除。

项目命令包含 create/show/edit、open/save/sh、push/pull、mount/unmount；forward 面向服务器，ls 和 stop 同时处理项目、scratch 与临时转发。原 project 与 window 用户分组移除；机器接口由 local 改为 api。`api project list/create/get/set` 统一读写完整定义，session 管理实际会话，transfer/binary/mount-probe 管理对应机器操作。

local 是保留的内置服务器名，无需连接配置。完整项目标识为 server/project；裸名称先检查本机，再按远端名称排序搜索。临时索引命中后，实际操作读取目标机器的最新定义；命中离线目标保留原目标并报告失败。缓存未命中时逐台读取指定项目定义，PROJECT_NOT_FOUND 继续查找，其他错误保留；解析目标独立于 tmux 状态，支持从旧版远端拉取更新。create 的裸名称默认本机，空参数向导提供本机和远端选择。

ls 并发刷新，每台服务器的版本与项目/会话查询合并为一次 SSH。终端先显示缓存和 syncing，逐项更新后输出最终列表；管道与 JSON 仅输出一次最终结果。缓存位于系统临时目录的用户私有目录，按客户端配置根和连接信息的哈希隔离，0600 文件原子替换。成功空列表替换旧快照；失败保留更新时间与缓存。旧版 API 标记 upgrade-required；部分失败返回 9，完整列表在 error.details。

每次机器请求通过 shell 顺序执行顶层 version、`api version --require` 与实际子命令。用每次生成的随机标记记录各段输出和退出码，本地严格解析。API gate 成功后才执行读写，不依赖 jq 或新增请求封装。多项独立查询使用同一 SSH 批次；stdin 保留给实际写操作。旧服务端显示已读取版本和 upgrade --remote 指引，升级通过上传已验证候选程序引导，原 API 不可用时仍可执行。

create、open 缺失项目和 edit 使用同一份草稿向导。目录、窗口和映射全部收集并验证，最终确认后再写入；完整创建通过 api project create --stdin 原子完成。edit 预填原值并携带原 revision。L 映射的服务地址一次输入 host:port，客户端监听差异在 client.overrides 中按目标名称和端口名称声明，UUID 关联保存在内部绑定文件。保存定义与保存 override 的部分失败分别报告。

新建项目 tmux session 使用 `tdev-project-<name>`，UUID 标记验证归属并支持复用旧名称的会话，保留原 session ID 和连接。新项目窗口 main；sh --name 指定新窗口名称，默认 shell。open 默认只建立会话、转发和终端；--mount 显式挂载，独立 mount/unmount 保留。挂载路径按项目 UUID 保存在本机 override；带 shell 的 open 退出时释放本次新建挂载；预先存在及其他使用者所需挂载保留。本机项目直接进入 tmux，转发用本地 TCP listener，文件传输复用暂存与哈希校验。

## v0.0.3 连接向导与配置发现

`setup` 从本机已有 tdev 连接和 SSH Host/Include 发现候选，支持搜索、序号选择和直接填写地址。读取 SSH 配置时仅提取展示字段，避免为了展示列表执行 Match 命令。向导本身不受单次 SSH 超时限制，每次远端请求独立计时；Ctrl-C 或 EOF 退出。参数形式和 JSON 机器接口保留。

验证连接后探测已有远端程序，读取远端项目定义，按需提示安装。新地址使用私有 SSH profile，既有服务器保留原配置目录与偏好。提交本机连接前重新读取并检查同一服务器配置，冲突时停止，其他服务器的并发改动保留。

主配置的 `client` 块保存连接、重连和本机 override 偏好，支持 client.include 拆分；旧 client.yaml、overrides.yaml 在首次保存时备份迁移。`ls` 和 `open` 每次发现远端定义后合并，覆盖按项目 UUID 和稳定 forward ID 绑定；过期身份、已删除映射、重复监听和非法端口在执行前报错。`get` 保持读取远端原始定义，避免 `save` 把客户端差异写回远端。共享定义通过 edit 修改。

## v0.0.2 安装与分发

提供四平台的二进制和压缩包。发布时从已签名 manifest 生成版本专属安装脚本，内置发布公钥与各平台的 SHA-256。bootstrap 用固定摘要校验二进制后执行候选程序，由候选程序再次验证 Ed25519 manifest、版本和协议。普通安装复用系统 SHA-256 工具；自定义可信公钥模式保留 OpenSSL 3+ 签名校验路径。

默认在线安装记录 `releases/latest/download`，后续 `tdev upgrade` 复用已保存的公钥获取最新签名包。交叉构建使用 `-trimpath -buildvcs=false`，避免产物携带工作目录或构建时工作树状态。

`tdev path` 默认输出当前 shell 的配置命令；`--write` 为用户启动文件写入独立标记块。写入持有配置锁，备份已有内容并保留权限和符号链接；修改前再次检查文件内容，重复执行保持幂等。安装器默认配置 PATH，自定义安装目录需 `--add-path`，或使用 `--no-modify-path` 跳过。当前父 shell 由用户执行打印的命令或新开终端后生效。

源码发布于 [GitHub](https://github.com/JourneyBean/tdev)。

## 已实现的第一版范围

项目配置、窗口与保存转发定义、tmux 会话、setup、ls、open、save、sh、stop、
forward、push/pull、mount/unmount、doctor、install/upgrade/rollback 已提供实际实现。
远端通过按需启动的 CLI/attach 进程管理配置与会话。
HTTP 域名代理的配置、独立使用权和停止行为见 [Web 服务转发](web-services.md)。

项目文件采用具名项目声明，支持 config.yaml 主配置及 include；无主配置时扫描 projects/*.yaml。手写格式与机器 API 模型分离，解析拒绝重复 key、未知字段、多文档和 YAML 别名。
修改持有项目锁与配置根共享锁，比较内部 revision、检查源文件内容，保留完整源文件备份后原子写入；配置默认 0600。
api 接口无确认交互，--json 返回单一协议响应；客户端按 error.code 区分远端错误和连接错误。
协议握手同时检查 schema 和所需 capability，不以程序补丁版本完全相同作为前提。

## 转发所有权与就绪

每条 L/R 映射单独建立 SSH master，控制 socket 位于用户私有临时目录。
建立 master 后，通过 `ssh -O forward` 获取监听建立的确认；控制请求使用独立的空 SSH
config，避免把用户 config 中保存的其他转发也提交给本次 master。
保留 SSH alias 的连接、认证和 ProxyJump 等能力；不接管用户已有 ControlMaster。

映射分别监督并使用 forward 重连策略。冲突不会杀死其他监听，保存定义与实际连接状态
分别报告。前台 forward 由 daemon 按使用权管理，退出时取消自己的映射并关闭连接，随后删除控制 socket。open 的映射由 daemon 按使用权管理，后台状态通过 daemon status 查询。
ready 表示 SSH 监听已建立；应用健康由应用自身检查。

## 终端重连

全局、服务器覆盖和 CLI 覆盖依次生效。attempts 支持 0、非负整数及 always；N 表示
初始尝试之外追加 N 次。等待和连接尝试受取消 context 控制，Ctrl-C 返回 130。
交互 SSH 直接继承终端文件描述符，键盘 Ctrl-C 在 raw 模式下作为远端输入传递。
退出或断线后恢复终端状态。

重连始终查询原会话的 session ID 与随机 generation；缺失或被替换时结束，不再次 ensure。
attach 的就绪检查依据远端 tmux 实际 client PID，避免仅因探测成功就重置预算。
连接稳定至少 max(重试间隔, 1s) 后才重置本次失联计数，防止快速连接/断开空转。
连续断线集成测试在第一次恢复后留出附着查询和稳定计时的时间，并分别验证两次恢复的终端输出与重试计数。
重连使用批模式，认证和 host key 问题不会持续弹交互提示。

连接故障结合连接阶段和 SSH 诊断分类；首次失败使用诊断白名单识别可重试故障，未知
原因保守退出。控制连接使用 INFO 日志级别，保留故障诊断和用户 locale。

## 传输一致性

单文件 push/pull 到已有目录时保留源文件名，包括 pull 的 ./ 目标；目标为显式文件名时支持重命名。CLI 在目标机器上先展开目录，再复用精确路径计划、覆盖确认和并发快照校验，目录源继续按内容合并。push 通过 api transfer plan --source-name 传递 basename，并协商 transfer-file-directory-v1 能力；pull 在客户端解析目标，兼容原有远端传输响应。basename 校验拒绝路径穿越，符号链接目标继续拒绝。

采用系统 scp/SFTP，暂存文件以编号命名，避免把用户文件名交给远端 shell 或 glob 解释。
目录内容合并进精确目标目录，保留空目录，不删除无关文件，不随目标存在与否改变层级。
覆盖前展示目标；提交前检查快照和 SHA-256，再逐文件原子替换。
目录按文件提交，部分失败时保留已提交文件并报告进度。

符号链接和特殊文件在第一版明确拒绝。UTF-8 字节保持原样，不自动重命名或统一 Unicode
形式。Mac 目标在写入前保守拒绝大小写和规范化等价名称，以免发生别名覆盖。
断线可能使远端暂存目录未能清理，错误会给出 transfer ID；可通过 api transfer abort 清理
经 receipt 验证的本次暂存目录，不扫描删除其他目录。

## SSHFS 生命周期与 Mac 兼容

挂载前核对目录内容和实际 mount inventory。记录实际来源、文件系统 ID、项目 ID 和 token；
卸载先核对当前挂载身份。若有 lsof，则先查询占用 PID，busy 时拒绝；不强制卸载或按 PID
单独判定归属并杀进程。unmount 只依赖本地连接配置和挂载记录，不需要服务器在线。

当前 SSHFS 3.7.5/macFUSE 5.4 组合的默认后台 fork 路径实测失败。因此采用独立 session
中的 `sshfs -f`，stdin 为 /dev/null、stdout/stderr 为私有日志。mount 返回后文件系统进程继续
运行；卸载后自然退出。

macFUSE 可以覆盖 fsname，不能只凭期望的 fsname 验证归属，因此保存实际 source 和 FSID。
Mac 添加 noappledouble/noapplexattr，并通过远端独立探测检查 CJK/NFC 文件名、普通文件保存、
AppleDouble 和 com.apple.* 属性，成功后才设置 utf8_verified/metadata_verified。
这些探测需要项目根目录可写。探测仅删除带本次随机 token 的专属文件。

当前 libfuse3 不接受旧版 norm_insensitive 选项，改用实际可用的 iconv 模块：
`modules=iconv,from_code=UTF-8,to_code=UTF-8-MAC`。Mac 挂载按 NFC 远端名称工作；
混合 NFC/NFD 名称及等价重名仍是原生 SSHFS/macFUSE 的兼容边界，不自动改写远端名称。
参考 [macFUSE 文件名规范](https://github.com/macfuse/macfuse/wiki/File-Names-%28Unicode-Normalization-Forms%29)
和[挂载选项](https://github.com/macfuse/macfuse/wiki/Mount-Options)。

## 安装与信任

发布工具生成四平台裸二进制、tar.gz、SHA256SUMS、manifest 及 Ed25519 分离签名。
签名密钥由外部提供，工具不生成或保存生产私钥。首次安装显式提供独立可信的 PEM 公钥；
同源下载的 release.pub 不会自动获得信任。后续使用已安装 receipt 中的公钥和 HTTPS 源。

bootstrap 先通过 OpenSSL 3+ 校验签名校验表和二进制哈希，再执行候选程序；候选程序再次
校验 manifest、版本和协议，保留备份并原子安装。Go updater 直接验证签名 manifest，限制
下载大小、HTTPS 和安全重定向。远端不必访问发布网站：客户端验证后上传，远端校验上传
内容，再执行签名候选安装。更新不重启 tmux，不修改 authorized_keys，不执行 sudo。

二进制安装在验证候选后比较实际内容。相同内容保留目标文件，按需恢复 0755 权限；匹配当前哈希的 receipt 沿用已有回滚记录，下载源与信任信息更新为本次验证结果，内容相同的 receipt 跳过写入。缺少 receipt 的相同二进制直接登记；哈希过期的 receipt 清除旧回滚引用，损坏的 receipt 报错。只有二进制内容变化时创建新备份。安装状态根目录为 `${XDG_STATE_HOME:-~/.local/state}/tdev/`，相对的 XDG_STATE_HOME 按未设置处理。`installations/<规范化安装目标绝对路径的 SHA256>/receipt.json` 保存安装记录，`backups/` 保存该目标的二进制与历史 receipt；安装锁放在状态根目录，跨配置根目录的同一安装目标共享锁。

读取优先使用状态目录记录，缺失时兼容二进制旁的 `.tdev-install.json`。安装与回滚持锁迁移记录及其引用的完整备份链，也兼容配置根目录下曾使用的 `binary-backups/`。迁移逐级校验目标、哈希和记录对应关系，复制并原子写入新记录后清理旧文件，支持跨文件系统迁移。迁移失败保留旧数据；未被记录引用的文件保留原位。每次成功安装或回滚后，将回滚链限制为当前版本之前的两个版本，先原子更新最旧保留版本的 receipt，截断更早的引用，再清理当前目标备份目录中已失去引用的安装器备份。回滚后清理已恢复版本的备份副本；无关文件、目录和符号链接保留。远端 bootstrap 在目标机器解析 HOME、XDG_STATE_HOME 和安装目标路径，优先读取新记录，兼容旧记录，复用已信任的发布公钥与下载源。

旧安装器在二进制被外部替换后升级，可能把过期 receipt 复制给备份。迁移旧相邻目录或配置目录备份时，若备份哈希与父记录一致、随附 receipt 的安装目标正确而哈希过期，仅迁移已校验的二进制，并在此处截断 receipt 链。原始备份、过期 receipt 和其更早历史保留原位，供人工检查。回滚可恢复该二进制，恢复后结束自动回滚链。备份哈希损坏、receipt 格式错误、安装目标不符和新状态目录中的收据不一致继续报错。新安装创建备份时，仅关联与实际备份哈希一致的 receipt。

setup 自动读取已有连接，也支持使用现有 identity/agent 创建私有 SSH profile，Include 既有 SSH config。认证交给系统 OpenSSH，安装与传输需要可批模式认证的身份。缺少 tmux 等依赖时提示先准备环境。四平台签名二进制与安装脚本由公开 Release 分发。

## tmux 标题提醒

项目与 scratch 创建时设置运行中的 tmux 标题及 hook，已有会话在下次附着前补齐。本机和远端使用同一逻辑，状态与 hook 随 tmux 运行时保存。服务端标题模板输出项目或 scratch 的逻辑名称与窗口提醒标记，由客户端生成 `tdev: server/project`；任一窗口有原生 bell、activity、silence 提醒或失焦 bell 标记时加 `[!]`。开启 `monitor-activity` 时普通输出也属于提醒。agent 完成信号沿用应用发出的 bell。

`client-focus-out` 记录 session 失焦；此时当前窗口的 `alert-bell` 设置窗口选项 `@tdev_unfocused_bell`。重新聚焦清除当前窗口的补充标记；切换窗口清除进入窗口的补充标记。重新附着保留补充标记，附着或切换 session 后默认聚焦，等待终端后续焦点上报。其他窗口标记继续汇总，原生提醒由 tmux 清除。应用仅使用 tmux 命令与格式，无需 agent hook、后台进程或轮询。运行时配置 schema 与 hook 索引保证重复附着沿用同一组 hook；安装后的迁移策略见下文。

标题、bell-action 和 hook 作用于托管 session，monitor-bell 作用于其窗口，包括后续新建窗口。首次设置 session hook 时复制当时继承的同名全局动作，再追加 tdev 动作；已有本地动作保留。用户配置文件及全局标题、hook 保持原状。`focus-events` 是 server 级选项，需在首次附着前运行时开启，并保持到该 server 结束；同 server 的其他客户端也受此焦点上报设置影响。已附着的客户端需重新附着以请求终端焦点上报。终端缺少焦点上报时仍使用原生窗口提醒。早期隔离调研协议与结果保存在仓库本地 `.summary-web/`。

## 验证与回退

Shell 补全复用 Cobra 的 Bash V2 / zsh 脚本生成和隐藏补全协议。注册服务器、项目、SSH 别名及定义 ID 的候选函数；远端项目来自 `api project list` 原始定义，批模式 SSH 查询限时 1.5 秒，避免终端 Tab 等待交互认证或输出诊断。Bash 脚本提供私有帮助函数，兼容未安装 bash-completion 的环境。文件传输的本机路径继续使用 shell 文件补全。
安装器成功安装后可配置补全：管道脚本通过 `/dev/tty` 询问，支持显式选择或跳过；本机二进制 install 也提供对应选项。`completion install` 复用 shellpath 的备份、权限、符号链接及并发保护，在独立 completion 管理区块中加载绝对路径的二进制。共享 `.profile` 保持 POSIX sh 语法，并仅在匹配的交互 shell 中加载补全。

Shell 补全提供 local 与远端前缀，裸项目前缀并发查询全部目标，远端查询保持 1.5 秒上限。客户端项目管理通过新 API 读写，旧版服务端需要升级。向导终端输入使用 Bubble Tea/Bubbles，远端目录只读枚举，候选使用 NUL 分隔，过期查询结果丢弃。输入历史关闭，取消和外部信号恢复终端设置。

实际结果和待验证项见[验收记录](acceptance.md)。构建使用 Go 1.27.3，依赖记录于
go.mod/go.sum。运行产物无需 Go。

配置回退从 `<源文件>.<项目名>.rev-N.bak` 中取出目标项目声明并合并回源文件。旧格式迁移备份保留 `<源文件>.rev-N.bak` 命名。共享文件恢复保留其他项目的后续修改。
二进制回退使用 receipt 中带哈希的备份及 upgrade --rollback，外部修改会被拒绝覆盖。

## 安装后处理与 tmux 配置迁移

本机和远端的 install、upgrade、回滚以及签名安装脚本，在二进制提交并校验后执行目标程序的 `api binary post-install`。安装锁覆盖目标程序调用，避免另一安装替换正在处理的版本；相同内容重装也执行 hooks。安装记录或备份清理失败时，已校验目标的 hooks 仍执行，错误汇总为 PARTIAL_SUCCESS。固定注册顺序为 tmux-runtime、daemon-refresh，前一项失败后继续执行后一项。安装响应保留原安装字段并新增 post_install；失败时 error.details 保存安装结果和逐项报告，二进制保留供重试。

`tdev post-install` 补跑当前版本的处理，`--remote dev` 在登记的远端执行，机器入口为 `tdev --json api binary post-install`，能力名为 post-install-v1。每项处理都有超时并服从调用方的总超时和取消。已发布旧客户端首次升级仍执行旧流程，完成后运行目标路径的 post-install；回滚到缺少该入口的旧版本时报告部分成功，保留已恢复的二进制与配置。

daemon 在启动时记录程序摘要。refresh 在生命周期锁内比较目标摘要：一致时保持现有进程，变化或旧 daemon 未提供摘要时用目标程序重启；已停止的 daemon 保持停止。其他配置根的 daemon 由各自 post-install 管理。

tmux session 的 `@tdev_runtime_config_version` 记录配置 schema，当前为 2。缺失、0 或 1 迁移到当前版本，相等时跳过，更高值或未知旧提醒版本返回兼容错误并保留配置。`@tdev_alerts_version=1` 保留为旧客户端兼容标记；项目元数据 schema 与 session generation 保持原语义。版本最后提交，失败后保留原值供幂等重试。创建和附着共用迁移器，批量处理额外核对枚举时的 generation。

session 的 `@tdev_config_owner` 保存规范化配置根的摘要；项目按当前定义 UUID 匹配，普通、其他配置根及未完成的 session 保留。新 scratch 写入归属，旧 scratch 在显式附着时认领，批量认领需 `post-install --adopt-legacy-scratch`。迁移锁存放在共享用户状态根，以 tmux socket 和 session 标识区分，跨配置根串行化同一会话的认领。

迁移精确识别旧版 tdev hook，去除重复动作，保留用户动作及继承的全局动作。在 9000–9999 中选择所有相关 hook 均空闲的索引，并记录 `@tdev_runtime_hook_index`；重试复用该索引，冲突报告错误。原生提醒、失焦 bell 标记、已有焦点状态、窗口、pane 和 session generation 保留。首次开启 focus-events 或迁移旧标题协议时，为已附着会话返回 reattach_required；更新客户端并重新附着以加载焦点上报与客户端标题过滤器。

## 服务器临时转发

`forward [server]` 独立于项目和 tmux，要求显式提供 -L/-R。默认在监听就绪后返回；生成的 forward-… 组名及 server 随规则登记到当前客户端 daemon。后台组在 daemon restart 后恢复，stop server/name 删除整组及恢复登记。临时组与项目映射使用独立的所有权标识，端口冲突按正常监听错误处理。启动失败或取消时回收整组；恢复已有后台组时保留重连预算和恢复登记。

`--foreground` 使用存续连接绑定使用权，命令退出或客户端异常结束时释放监听；普通非交互命令的 timeout 不限制前台运行时长。daemon 终止时前台命令结束。ls 增加 forward 类型并展示临时组的监听状态，数据来自当前客户端的实时 daemon 状态，省去发现缓存；ls --type forward 省去远端项目与 tmux 查询。

项目共享映射统一由 edit 向导或 edit --stdin 修改。删除映射时清理当前客户端对应的 override；forward add/remove 入口移除。forward 位置参数补全使用服务器名称，stop 补全包含临时转发名称。已有 daemon 缺少临时组能力时，forward 提示执行 daemon restart。

## tmux 振铃透传调研

2026-11-10：[振铃透传调研](tmux-bell-forwarding.md) 确认 bell-action any、monitor-bell on 配合 visual-bell off 可沿原生路径发送 BEL。实现沿用原生机制及用户的 visual-bell 设置。连续事件可合并，多客户端各自接收，终端负责最终提醒呈现。

## 客户端标题与提醒状态调研

2026-11-11：[客户端标题调研](tmux-client-title.md) 确认原 tmux 模板覆盖附着前的 `tdev: server/project`。实现将连接名称留在客户端，由服务端通过标题 OSC 输出带版本的提醒状态，客户端过滤后生成完整标题，独立 BEL 继续透传。原生窗口提醒与失焦补充标志按窗口合并计数。真实 PTY 验证状态变化、已读清除和重新附着快照；本机 tmux 直接写附着 TTY，过滤通过 PTY 中继接入。

## 客户端标题过滤实现

客户端统一拦截 OSC 0/1/2，并处理 tmux/screen DCS 透传包裹；有效状态协议生成本地完整标题，其他标题写入丢弃。服务端 runtime schema 2 的模板仅包含项目或 scratch 名称及按窗口合并的提醒标记；连接名称保留在客户端。现有 hook、原生未读和补充标志沿用既有清除语义。实际显示保留 `[!]`，状态标记同时提供待查看窗口数量。

本机通过独立 PTY 中继以截获 tmux 对 TTY 的直接写入，转发 raw 输入和窗口大小，退出时停止输入读取、排空输出并恢复调用方终端。远端在本地过滤 OpenSSH 输出，API 附着保留原始流。过滤器跨读块解析，保留 UTF-8、非标题 OSC、普通图形 DCS 和独立 BEL；待识别字符串上限为 1 MiB，透传嵌套上限为 8 层，超限或未完成的相关缓冲丢弃。行为及兼容约束见 [终端标题](tmux-client-title.md)。

## AI skill 分发

`tdev` skill 源码位于 `internal/aiskill/tdev/SKILL.md`，通过 `go:embed` 随二进制进入签名与摘要覆盖范围。skill 指导 agent 使用已安装版本的 CLI 帮助、显式目标和 JSON 协议，区分客户端路由与目标机器 API，处理 revision 与部分成功结果。更新 skill 通过正常版本构建发布完成。

Skill 保留自动发现。触发描述限于用户要求使用 tdev CLI，或要求操作、排查明确由 tdev 管理的资源。通用 SSH、tmux、远程开发和 tdev 源码开发任务跳过该 skill。

`ai-skills` hook 追加在 tmux-runtime 和 daemon-refresh 之后，由已安装目标程序执行，沿用安装、相同内容重装、升级与回滚的锁和部分成功语义。每个 agent 目录采用独立内核锁串行同步，并通过临时文件和原子 rename 提交；内容末尾的摘要覆盖指引正文，用于识别人工编辑，摘要标记本身不承担发布来源认证。相同内容保留原 inode。skill 目录和入口符号链接视为冲突；用户配置的父目录可使用符号链接。

默认检测 Codex 当前用户目录、Claude Code 和 Pi 原生目录，以 PATH 上的 agent 命令或已有配置根作为候选依据。检测阶段只读，`skill list` 和目标机器的 `api binary skills list` 返回候选。交互安装逐项显示 agent 与路径、默认拒绝；`-y` 不代替 skill 确认。无终端和 JSON 的默认 auto 模式跳过写入，显式 `--skills detected` 或 agent 名单表示授权，none 模式全部跳过。每次操作独立确认，更新现有 skill 同样适用。

本机安装由前台客户端确认，将名单传给已安装程序的非交互 post-install hook；远端在已校验候选或目标程序中检测，由客户端确认后传入 API。bootstrap 在二进制安装后使用控制终端运行 skill 安装，以支持管道脚本。`skill install --agent codex-legacy` 提供旧版 Codex 目录兼容，已有旧版目录参与后续检测；`--directory` 支持其他 Agent Skills 工具的显式安装位置。

用户级 skill 与项目配置根独立。CLI 测试隔离 HOME 和 agent 环境变量，SSH 测试服务为目标进程设置临时 HOME 与 agent 目录，避免触及开发者的真实 skill。

## 手写项目配置与多文件存储

用户格式见[项目配置](configuration.md)。顶层名称定位项目，文件只负责组织；projects 为主配置保留块。主配置存在时只加载显式 include，没有主配置时兼容 projects/*.yaml 扫描。include 不递归，同一物理文件重复引用和同名项目均报错，不按加载顺序覆盖或跨文件合并字段。已有主配置的新项目直接追加主配置，避免创建落在 include 范围外的文件。

存储层将 dir、windows、ports 和 row/column 转换为现有 Project/Window/Pane/Forward 模型，机器协议及 tmux 归属标记保持原语义。窗口名称唯一；端口具名时以名称供 override 引用，匿名规则以方向和完整转发规则识别。叶 pane 名称可选，缺省按树位置生成；显式名称适合布局调整。

内部身份、revision、声明摘要和完整机器模型快照存入配置根 state/projects，作用域与项目定义一致。读取旧文件保留原模型，首次更新时迁移并备份。简洁文件的手工变更在下次读取时解析，语义变化增加 revision；仅格式和注释变化更新摘要。配置移动保持名称和身份，原有 tmux 与客户端 override 继续按内部身份匹配。

同一配置根的项目读写使用共享文件锁，避免两个项目同时修改多项目文件时相互覆盖。写回通过 YAML 节点树只修改发生变化的字段，保留其他项目、注释、顺序和未修改的简写；编码器可规范化缩进。保存整个源文件作为项目具名备份，外部编辑在写入前再次核对。外部编辑器不参与 flock，最终比较与 rename 之间存在很短的竞争窗口。

配置源文件与内部记录分别原子提交；源文件提交后记录保存失败返回 PARTIAL_SUCCESS。具体竞争窗口和平台覆盖限制集中记录于[验收记录](acceptance.md)。

## 统一客户端声明与 override

config.ClientDocument 汇总主配置和客户端片段，并记录每个服务器、override 及全局设置的来源。client 为保留顶层名称；项目 API 只读取项目定义，客户端在本机合并 ports、extra_ports 和 mount.path。全局 SSH 与重连参数沿用现有字段和优先级，向导省略默认值。

客户端保存持有 client/config 锁，身份绑定使用独立 client/bindings 锁，配置提交与项目读写共用 projects/store 锁。保存前核对读取的全部来源文件；新增条目进入主配置，已有条目按来源更新。首次建立主配置时显式包含默认项目片段，保留本机项目发现。修改前以内容摘要命名备份，多文件逐一提交，部分提交返回 PARTIAL_SUCCESS。

新声明通过 server/project 和端口名称引用资源。首次成功合并校验后持锁绑定 UUID；绑定不同的同名项目拒绝应用，reset 删除声明与绑定。自动标识和绑定保持在 state/client-bindings.json，未绑定的声明可提前写入配置；校验失败保持未绑定。挂载单独校验身份，已有有效配置在 daemon 路径中保持原语义。

旧客户端配置在没有新 client 块时读取。首次保存把全部旧设置迁入新块并将 UUID 转入内部绑定，原文件和 .legacy.bak 保留回退；新块存在后使用新配置来源。客户端配置与绑定分别提交，绑定写入失败通过 PARTIAL_SUCCESS 报告。并发与平台覆盖边界见[验收记录](acceptance.md)。


## HTTP 域名转发（2026-11-16）

项目模型和声明格式增加可选 `http`，保留既有 schema 与无 HTTP 项目的序列化。
字段随项目 API、源文件写回和 revision 校验传递；客户端独立配置 `http.port`，支持
include 来源和默认值省略。项目持有服务目标和域名，临时隧道监听仅在客户端内存中分配。

本地 daemon 复用现有私有控制接口和恢复登记，Web 路由独立于 shell lease 持久保留。
注册串行化，先验证全组域名冲突和代理端口，再创建路由；同定义复用，手动 open
可补齐自动启动跳过的服务，改变已有目标要求 stop/open。停止先移除恢复登记，
关闭该项目连接、隧道，最后一个路由释放代理端口。启动时异步重新读取项目自动策略，
监听失败和发现错误通过 warning 报告。

代理使用标准库 ReverseProxy，限制回环 IPv4 监听，并按注册的 Host 查找路由，拒绝 CONNECT
和绝对请求目标。Rewrite 保留应用 Host，重建转发头，流式响应立即 flush。
每条远端路由通过已有 forward.Group 在共享 OpenSSH 控制连接上管理动态本地 TCP 监听，
复用 HTTP 重连预算及认证错误分类。监听预分配与 SSH 绑定之间的端口竞争通过 SSH
确认结果报告失败；只有已绑定的隧道进入 ready。隧道不可用和上游连接失败返回 503，
应用 5xx 原样返回。停止跟踪的上游 TCP 连接使已升级 WebSocket 一并退出。
状态和 ps 展示声明、路由与传输状态，请求头、URL 路径和正文不写入日志。

## README 与使用文档

README 面向首次接触项目的用户，以使用场景和亮点开篇，按安装、快速开始、日常操作与文档导航组织。保留常用命令和最小配置示例，详细项目与会话操作、连接偏好、传输和诊断集中于 `docs/usage.md`，目标机器接口集中于 `docs/api.md`。安装、配置、Web 与连接生命周期继续由各专题文档说明。


## Web 服务默认自动启动（2026-11-16）

`http[].autostart` 为可选布尔值，省略和 true 均允许自动启动，false 保留手动 open。
机器模型使用可选字段兼容旧 API 的缺省响应，源文件写回保留显式值。路由比较仅使用
实际端点，省略与显式布尔值以及 JSON 解码后的指针身份保持重复 open 的幂等性。
手动 open 可补齐自动启动时跳过的服务；修改已有目标仍需 stop/open。

CLI daemon 提供独立的发现回调，本地监听就绪与后台项目发现并发运行。每个已配置
服务器和本机独立读取项目；远端通过非交互的共享控制 master 调用 project list，
沿用 API gate、SSH 配置、连接超时和诊断隐私规则。发现失败使用该服务器的 HTTP
重连预算，永久认证或配置错误停止重试。当前错误进入 daemon status/inspect 的
warnings，发现恢复后清除临时告警。发现成功后，本轮后续恢复由已有隧道重连承担。

自动启动服务由当前项目配置驱动，启动时重新发现；生产 CLI 的旧 Web 恢复快照在
加载时清除，避免历史手动 open 或旧策略覆盖当前 false。显式打开仍登记当前服务，
同时防止稍后完成的自动发现缩减其路由集合。web stop 与登记串行化，并为该项目
记录仅本代 daemon 有效的停止标记，覆盖发现仍在进行的时序。daemon stop 保留原有
停止标记和启动锁行为；每次显式 start/restart 重新判断自动策略。应用进程和操作系统
登录启动项保持各自的管理方式。

## 工作项、资源与连接列表（2026-11-17）

`ls` 按工作项汇总运行中的项目、scratch 和临时转发组；项目只启用转发、Web 或
挂载时也进入概览。`project ls` 展示全部定义，`session ls` 每行一个真实 session，
`forward ls` 每行一条 TCP 映射，`web ls` 每行一条路由。
顶层 `ls --all` 复用 `--include-inactive` 的未启动项视图，可与 `--server` 组合。
两种视图默认查询本机和全部已配置的远端。资源子命令的 `--all` 继续选择全部服务器。
顶层概览在本机缺少 tmux 时回退到项目定义，并将本地临时会话视为空列表。
该条件下查询成功退出，本地 TCP、Web、挂载和远端发现照常处理。
文本与 JSON items 使用相同渲染数据；JSON 原始发现数组保留完整配置和状态。
健康状态在展示层统一为 running，协议中的原始 ready 等状态保持兼容。

`connection ls` 和 `ps` 共享执行入口与输出模型，每个实际 master 只列一行并合并
资源引用；本机 TCP/Web 按承载 daemon 进程合并，SSHFS 使用独立 helper PID。
SERVER 是进程所在的观测机器，资源引用使用目标服务器限定的名称。
`--verbose` 保留逐 daemon、socket、分配和通道诊断。连接 ID 来自实际 socket 与 PID
的摘要，宽资源表复用相同算法，保持共享、替换和归属的含义一致。

新增 ResourceRef 只记录服务器、工作项、资源类型及服务标识。
项目 TCP 在启动时登记引用，共享监听按前台 owner 或后台登记保存所有使用者；
前台释放清除对应引用，后台多项目引用随已有恢复登记重建。
Web 快照携带路由归属与实际目标，声明变化后仍能展示旧运行端点。
终端 allocation 增加服务器和 scratch 标识，tmux 会话快照增加实际附着客户端数。
宽表读取已有 daemon 的 inspect，服务查询保持生命周期操作独立。

## 内置 AI skill 与命令帮助

Skill 记录客户端路由与目标机器 API 的归属、资源生命周期、JSON 视图与原始快照的区别，
以及部分成功和项目 revision 对重试的影响。命令发现、参数和默认值由已安装 CLI 的
逐级 `--help` 提供，按当前版本查询。

## v0.9.0 升级兼容（2026-11-17）

HTTP 为可选字段，客户端缺省代理端口由读取默认值提供；已有配置按原有首次保存流程
备份迁移。此次沿用项目/机器 schema 1 和 tmux runtime 2，新增客户端数属于只读快照。
post-install 保持 tmux-runtime、daemon-refresh、ai-skills 的原有顺序。
真实 v0.8.0 二进制的跨版本验收保留配置字节、UUID/revision、session/generation、
pane/PID，并恢复已有 TCP 监听和受管理 skill；停止标记在刷新后继续生效。

旧 TCP 恢复登记的资源引用缺省合法。恢复保留原请求键、监听和临时组身份，项目来源
缺失时维持未知；显式 open --only forward 复用已有监听并写入归属，避免按当前配置
猜测历史项目身份。HTTP 项目涉及旧程序不认识的新字段，回滚配置沿用兼容备份策略。
稳定版使用 v0.9.0 标签与现有签名 CI 发布，沿用安装信任公钥。

## Web 域名默认后缀

项目声明可保存小写短主机名或完整 `*.localhost` 域名。短名在客户端生成生效域名，
默认使用 `tdev.localhost`，并读取 `client.http.domain_suffix`。项目文件和机器 API
保留声明值，手动打开、自动启动和列表使用展开后的域名。注册时校验完整域名和冲突，
daemon 恢复登记保存生效域名，代理仅向已注册的域名转发。

## Web HTTPS 入口与上游

HTTP 和 HTTPS 使用各自的回环 TCP 监听器，共用路由表。HTTPS 在自己的监听器
上使用标准库 TLS。启动时同时绑定两个端口，任一绑定失败时释放已绑定的端口。
HTTPS 按 SNI 从已注册路由选取
自签名证书，证书和私钥保留在内存中。状态保留原有 `url`，另提供 `https_url`。
`target_scheme` 随路由定义保存，缺省和显式 `http` 视为同一个端点。HTTPS 上游通过
既有连接和 SSH 隧道建立 TLS，使用项目的目标主机名作为 SNI，跳过证书校验。
两段连接分别选择协议，沿用 HTTP/1.1 WebSocket upgrade。

HTTP 和 HTTPS 默认使用 24880 和 24881。显式客户端配置优先。HTTP 使用 24881
且 HTTPS 端口缺省时，HTTPS 使用 24880。旧的 daemon 登记缺少 HTTPS 端口时，
由同一默认规则补齐。

## Web 配置向导

`web setup` 复用终端输入、确认和服务器选择。客户端设置沿用配置写回逻辑，保留
`client.include` 来源。保存时获取客户端配置锁并重新读取，遇到同一组 Web 设置的
并发修改时报告配置冲突。项目向导将路由写入项目所在机器，并使用读取时的 revision
提交，可检测交互期间的并发修改。提交前校验声明及本客户端展开后的域名。

删除操作先展示所选路由，再要求显式确认。确认后用同一 revision 保护写回项目，
只从项目定义中移除所选项。活动路由沿用 Web 启停命令的生命周期。

### SSH 隧道流量计量

Web 代理按路由累计上游连接实际读写字节。daemon 管理的 TCP 映射通过私有
Unix socket 连接计数中继与系统 OpenSSH。`-L` 由本机中继监听映射地址，
`-R` 由 OpenSSH 监听远端端口，并由中继连接本机目标。两端分别转发半关闭。
每条映射独立计数，普通重连沿用计数器，客户端按注册 ID 匹配两次快照。
本机 daemon 只在内存中保存字节计数；采样使用私有控制接口，无需查询 SSH channel。
