#!/bin/bash
# 启动 Control（仿 nat_cp start_all.sh，实际委托 controlctl）。
exec "$(dirname "$(readlink -f "$0")")/controlctl" start
