#!/bin/bash
# 安装脚本（仿 nat_cp install.sh 的流程精简：只装 Control 自身；
# systemd 单元文件由本脚本现场生成，Ubuntu 22.04 可直接用）。
#
# 用法（在解压后的安装包目录内执行，需 root）：
#   ./install.sh
#
# 效果：
#   - 程序装到 /opt/fagw/fagw-control/bin/control，
#     配置到 /opt/fagw/fagw-control/bin/conf/control.yaml
#     （与 fagw-cp 的 /opt/fagw/fagw-cp 同级，遵循 fagw 组件的目录惯例）
#   - 脚本装到 /opt/fagw/fagw-control/scripts/，
#     并提供 /usr/local/bin/controlctl 快捷入口
#   - 注册 systemd 服务 fagw-control
#     （/usr/lib/systemd/system/fagw-control.service），开机自启，并立即启动
#   - 日志目录 /var/log/fagw-control，logrotate 每日轮转
#   - 若此前已安装：先停服务，把旧配置备份到 /home/fagw-control_conf，
#     装完后恢复旧配置（新配置示例不会覆盖你的已有配置）
set -e

CUR_PATH="$(dirname "$(readlink -f "$0")")"
CONTROL_ROOT="/opt/fagw/fagw-control"
CONTROL_BIN="${CONTROL_ROOT}/bin"
CONTROL_CONF_DIR="${CONTROL_BIN}/conf"
VERSION_FILE="${CUR_PATH}/bin/conf/control_version.txt"
LOG_PATH="/var/log/fagw-control"
CONF_BACKUP="/home/fagw-control_conf"
SERVICE_NAME="fagw-control"

die() {
    echo "error: $1" >&2
    exit 1
}

[ "$(id -u)" = "0" ] || die "install.sh must run as root"
[ -f "${CUR_PATH}/bin/control" ] || die "bin/control not found, run inside the extracted package dir"
[[ -f "$VERSION_FILE" && $(<"$VERSION_FILE") =~ [^[:space:]] ]] || die "control_version.txt missing or empty"

env_check() {
    # 停掉旧服务（若存在），避免替换二进制时进程还在跑
    if command -v systemctl >/dev/null 2>&1; then
        systemctl stop "${SERVICE_NAME}" >/dev/null 2>&1 || true
    fi
    # 备份旧配置，装完恢复，不覆盖现场配置
    rm -rf "${CONF_BACKUP}"
    if [ -f "${CONTROL_CONF_DIR}/control.yaml" ]; then
        mkdir -p "${CONF_BACKUP}"
        cp -f "${CONTROL_CONF_DIR}/control.yaml" "${CONF_BACKUP}/"
        echo "old config backed up to ${CONF_BACKUP}/control.yaml"
    fi
    mkdir -p "${CONTROL_ROOT}" "${CONTROL_BIN}" "${CONTROL_CONF_DIR}" "${LOG_PATH}"
}

install_control() {
    cp -f "${CUR_PATH}/bin/control" "${CONTROL_BIN}/control"
    chmod +x "${CONTROL_BIN}/control"
    if [ -f "${CONF_BACKUP}/control.yaml" ]; then
        cp -f "${CONF_BACKUP}/control.yaml" "${CONTROL_CONF_DIR}/"
        echo "old config restored: ${CONTROL_CONF_DIR}/control.yaml"
    else
        cp -f "${CUR_PATH}/bin/conf/control.yaml" "${CONTROL_CONF_DIR}/"
        echo "installed example config, edit it before starting: ${CONTROL_CONF_DIR}/control.yaml"
    fi
    # 安装和升级都使用新包的版本号，只保留原有的 control.yaml。
    cp -f "$VERSION_FILE" "${CONTROL_CONF_DIR}/"
    mkdir -p "${CONTROL_ROOT}/scripts"
    cp -f "${CUR_PATH}/scripts/"* "${CONTROL_ROOT}/scripts/"
    chmod +x "${CONTROL_ROOT}/scripts/"*
    ln -sf "${CONTROL_ROOT}/scripts/controlctl" /usr/local/bin/controlctl
}

_gen_service() {
cat << EOF > /usr/lib/systemd/system/${SERVICE_NAME}.service
[Unit]
Description=Fusion Access GW Control Service
After=network.target
Wants=network.target

[Service]
Type=simple
User=root
Group=root
ExecStart=${CONTROL_BIN}/control -config ${CONTROL_CONF_DIR}/control.yaml
Restart=on-failure
RestartSec=5s
LimitNOFILE=65536

[Install]
WantedBy=multi-user.target
EOF

    systemctl daemon-reload
    systemctl enable "${SERVICE_NAME}"
}

install_logrotate() {
    cat > /etc/logrotate.d/${SERVICE_NAME} << EOF
${LOG_PATH}/control.log {
    daily
    rotate 10
    size 20M
    missingok
    notifempty
    sharedscripts
    delaycompress
    copytruncate
}
EOF
}

env_check
install_control
_gen_service
install_logrotate

if [ "${CONTROL_NO_START:-0}" = "1" ]; then
    echo "installed (service not started, start with: controlctl start)"
    exit 0
fi

echo "starting ${SERVICE_NAME}..."
systemctl restart "${SERVICE_NAME}"
sleep 1
systemctl status "${SERVICE_NAME}" --no-pager || true
echo
echo "installed. control it with: controlctl {start|stop|restart|status}"
echo "config: ${CONTROL_CONF_DIR}/control.yaml"
echo "logs:   ${LOG_PATH}/control.log (or journalctl -u ${SERVICE_NAME} -f)"
echo "test:   curl http://127.0.0.1:10002/hello"
