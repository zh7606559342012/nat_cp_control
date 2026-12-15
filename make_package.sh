#!/bin/bash
# 打包脚本（仿 nat_cp make_package.sh 的用法与包结构）。
#
# 用法：
#   ./make_package.sh <version>     例如：./make_package.sh v0.1
#
# 产物：
#   fagw-control_setup_<version>.tar.gz，解压后得到 fagw-control_setup_<version>/：
#     bin/control                 主程序（安装到 /opt/fagw/fagw-control/bin/control）
#     bin/conf/control.yaml       生产配置示例（安装时不会覆盖已有配置）
#     bin/conf/control_version.txt 打包版本
#     scripts/controlctl          启停/status 统一入口
#     scripts/start_all.sh / stop_all.sh / status_all.sh
#     install.sh / upgrade.sh
#     README.md
#
# 部署流程：把 tar.gz 传到目标机（Ubuntu 22.04），解压后进目录执行 ./install.sh。
set -e

VERSION="$1"
CURRENT_PATH="$(pwd)"

die() {
    echo "error: $1" >&2
    exit 1
}

usage() {
    echo "./$(basename "$0") <version_tag>"
    echo "example: ./$(basename "$0") v0.1"
    exit 0
}

[ -n "${VERSION}" ] || usage
command -v go >/dev/null 2>&1 || die "go toolchain not found in PATH (run ./initial_compile.sh first)"

compile_code() {
    cd "${CURRENT_PATH}"
    go env -w GO111MODULE=on
    go env -w GOPROXY=https://goproxy.cn,direct

    # 本工程无 CGO 依赖，静态编译，目标机无需装任何运行时库。
    export CGO_ENABLED=0

    # 用 download 而不是 tidy：
    # tidy 会重算依赖并改写 go.mod / go.sum，当构建机的 Go 版本高于开发机时
    # 可能悄悄抬高 go 指令或升级间接依赖，导致开发机反而编不过。
    go mod download

    go build -ldflags "-X 'main.Version=${VERSION}'" -o main/control ./main
    [ -f main/control ] || die "go build failed"
    echo "built: $(go version | awk '{print $3}') / $(go env GOOS)/$(go env GOARCH) / CGO_ENABLED=$(go env CGO_ENABLED)"
    cd "${CURRENT_PATH}"
}

package_all() {
    BINARY_FILENAME="fagw-control_setup_${VERSION}.tar.gz"
    PKG_PATHNAME="fagw-control_setup_${VERSION}"

    [ -f "${BINARY_FILENAME}" ] && rm -f "${BINARY_FILENAME}"
    [ -d "${PKG_PATHNAME}" ] && rm -rf "${PKG_PATHNAME}"
    mkdir -p "${PKG_PATHNAME}/bin/conf"
    mkdir -p "${PKG_PATHNAME}/scripts"

    # bin
    cp "${CURRENT_PATH}/main/control" "${PKG_PATHNAME}/bin/"
    chmod +x "${PKG_PATHNAME}/bin/control"
    # conf（安装时若已有配置则不覆盖，见 install.sh）
    cp "${CURRENT_PATH}/main/conf/control.yaml" "${PKG_PATHNAME}/bin/conf/"
    printf '%s\n' "${VERSION}" > "${PKG_PATHNAME}/bin/conf/control_version.txt"
    # scripts（源自 main/scripts，与 nat_cp 的 main/scripts 对应）
    cp "${CURRENT_PATH}/main/scripts/"* "${PKG_PATHNAME}/scripts/"
    chmod +x "${PKG_PATHNAME}/scripts/"*
    # top-level
    cp "${CURRENT_PATH}/install.sh" "${PKG_PATHNAME}/"
    cp "${CURRENT_PATH}/upgrade.sh" "${PKG_PATHNAME}/"
    cp "${CURRENT_PATH}/README.md" "${PKG_PATHNAME}/"
    chmod +x "${PKG_PATHNAME}/install.sh" "${PKG_PATHNAME}/upgrade.sh"

    # 兜底清洗：源文件若被 Windows 工具转成 CRLF，包内脚本一律剥掉行尾 CR，
    # 否则目标机执行报 "/bin/bash^M: bad interpreter"。同时保证可执行位。
    for f in "${PKG_PATHNAME}/install.sh" "${PKG_PATHNAME}/upgrade.sh" "${PKG_PATHNAME}/scripts/"*; do
        sed -i 's/\r$//' "$f"
        chmod +x "$f"
    done

    tar -czf "${BINARY_FILENAME}" "${PKG_PATHNAME}"
    echo "package built: ${CURRENT_PATH}/${BINARY_FILENAME}"
}

compile_code
package_all
# 清理构建产物，不进包
rm -f "${CURRENT_PATH}/main/control"
