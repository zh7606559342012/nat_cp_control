# nat_cp_control

融合接入网关控制服务（最小框架版）。Go + Gin，框架、目录与运维脚本
仿 [nat_cp](https://github.com/zh7606559342012/nat_cp)，目标机 Ubuntu 22.04，
systemd 管理，日志写文件。

当前接口：

| 方法 | 路径      | 说明         |
| ---- | --------- | ------------ |
| GET  | `/hello`  | hello world  |
| GET  | `/health` | 健康检查     |
| GET  | `/version` | 查询运行中的程序版本，返回 `{"version":"v0.1"}` |
| GET/POST | `/api/bs/count`   | 基站总数，POST body `{"ips":[...]}` 查一个或多个网关，转发各 agent `/monitor_agent/v1/gnb/count` 并汇总 |
| GET/POST | `/api/bs/anomaly` | 最新异常分数（基站 id/ip/分数/时间），POST body `{"ips":[...],"page":1,"page_size":10}`，多网关合并按分数降序分页 |

bs_network agent 地址在 `control.yaml` 的 `bsAgentURL` 配置
（默认 `http://127.0.0.1:20000`，其端口作为各网关 agent 的默认端口）；
GET 不带 body 时查默认 agent；某个网关不通时其余照常返回、失败的列在
`errors` 里，全部不通返回 502。

## 目录结构

```
nat_cp_control/
├── install.sh              # 安装（需 root，解压安装包后执行）
├── upgrade.sh              # 升级（--no-start 只替换不重启）
├── make_package.sh         # 打包：./make_package.sh v0.1
├── initial_compile.sh      # 检查 Go 工具链并设置模块代理
├── go.mod / go.sum
└── main/
    ├── main.go             # 入口：配置 → 日志 → modules
    ├── conf/
    │   ├── config.go       # YAML 配置加载与默认值
    │   ├── logger.go       # 全局 logrus 日志（写文件）
    │   └── control.yaml    # 配置示例
    ├── modules/
    │   └── modules.go      # 启动编排与优雅退出
    ├── server/
    │   └── server.go       # Gin 引擎与路由
    └── scripts/
        ├── controlctl      # 启停/status 统一入口
        └── start_all.sh / stop_all.sh / status_all.sh
```

## 编译打包（构建机）

```bash
git clone https://github.com/zh7606559342012/nat_cp_control.git
cd nat_cp_control
chmod +x *.sh main/scripts/*   # 快照推送不保留可执行位，克隆后先补上
./initial_compile.sh           # 需 Go >= 1.22
./make_package.sh v0.1         # 产物 fagw-control_setup_v0.1.tar.gz
```

若报 `Permission denied`，就是少了上面 `chmod +x` 一步。
若报 `/bin/bash^M: bad interpreter`，说明脚本被转成了 Windows 换行（CRLF），
先转回 Unix 换行再执行（仓库已带 `.gitattributes` 强制 LF，正常克隆不会出现）：

```bash
dos2unix *.sh main/scripts/*
# 没有 dos2unix 时用 sed 代替：
sed -i 's/\r$//' *.sh main/scripts/*
chmod +x *.sh main/scripts/*
```

打包时 `make_package.sh` 还会自动清洗包内脚本的 CRLF 并补可执行位，
所以只要打包这步能跑，安装包里的脚本一定是干净的。

静态编译（CGO_ENABLED=0），目标机无需安装任何运行时库。

## 安装（目标机 Ubuntu 22.04，需 root）

```bash
tar xzf fagw-control_setup_v0.1.tar.gz
cd fagw-control_setup_v0.1
./install.sh
```

安装效果：

- 程序：`/opt/fagw/fagw-control/bin/control`
- 配置：`/opt/fagw/fagw-control/bin/conf/control.yaml`（已有配置不覆盖）
- 版本文件 `/opt/fagw/fagw-control/bin/conf/control_version.txt` 在安装和升级时随程序更新。包内版本文件缺失或为空时，脚本会在停服前退出。
- systemd 服务：`fagw-control`（开机自启，崩溃自动拉起）
- 日志：`/var/log/fagw-control/control.log`（logrotate 每日轮转）
- 快捷命令：`controlctl {start|stop|restart|status}`

验证：

```bash
curl http://127.0.0.1:10002/hello
# {"message":"hello world"}
curl http://127.0.0.1:10002/version
# {"version":"v0.1"}
cat /opt/fagw/fagw-control/bin/conf/control_version.txt
# v0.1
systemctl status fagw-control
tail -f /var/log/fagw-control/control.log
```

## 配置

`control.yaml` 三项：

```yaml
listen: 0.0.0.0:10002                          # HTTP 监听地址
logLevel: info                                 # debug / info / warn / error
logPath: /var/log/fagw-control/control.log     # 日志文件
```

改完配置 `controlctl restart` 生效。

## 本地开发运行

```bash
go run ./main -config main/conf/control.yaml
# 另开终端：curl http://127.0.0.1:10002/hello
```

注意示例配置的 logPath 在 `/var/log` 下，普通用户无权限时日志自动
回退到 stderr，不影响启动；本地调试可把 logPath 改到当前目录。
