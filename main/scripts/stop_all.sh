#!/bin/bash
# 停止 Control（仿 nat_cp stop_all.sh，实际委托 controlctl）。
exec "$(dirname "$(readlink -f "$0")")/controlctl" stop
