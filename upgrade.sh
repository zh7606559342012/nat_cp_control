#!/bin/bash
# 升级脚本（仿 nat_cp upgrade.sh 的流程）。
#
# 用法（在解压后的新版本安装包目录内执行，需 root）：
#   ./upgrade.sh            # 升级并自动重启服务
#   ./upgrade.sh --no-start # 只替换文件，不重启（-u 同义）
#
# 行为：停服务 → 备份旧配置到 /home/fagw-control_conf → 替换二进制与脚本 →
# 恢复旧配置 → 刷新 systemd 单元 →（默认）重启服务。日志不动。
# 本质上与 install.sh 相同（install.sh 已处理旧配置保留），
# 保留 upgrade.sh 是为了与 nat_cp 的运维习惯一致。
set -e

CUR_PATH="$(dirname "$(readlink -f "$0")")"
NoAutoStart=0

while [[ $# -ge 1 ]]; do
    case "$1" in
        -u|--no-start)
            NoAutoStart=1
            ;;
        -h|--help)
            echo "./upgrade.sh [--no-start]"
            exit 0
            ;;
    esac
    shift
done

if [ "${NoAutoStart}" = "1" ]; then
    # 只替换文件：install.sh 跳过启动段，服务保持停止
    CONTROL_NO_START=1 "${CUR_PATH}/install.sh"
    echo "upgraded (service left stopped, start with: controlctl start)"
else
    "${CUR_PATH}/install.sh"
fi
