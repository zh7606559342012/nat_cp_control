#!/bin/bash
# 查看 Control 状态（仿 nat_cp status_all.sh，实际委托 controlctl）。
exec "$(dirname "$(readlink -f "$0")")/controlctl" status
