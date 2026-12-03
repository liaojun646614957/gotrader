#!/usr/bin/env bash
# scripts/cron.sh — oneshot 模式入口，给 cron 调用。
#
# 设计原则（Linus "实用主义"）：
#   - 进程跑完即退，不留长连接、不占内存
#   - 每次启动写一行日志，失败也写——出问题方便排查
#   - 实盘前的同样护栏：检测 live: true 直接拒启（要跑实盘自己手动起）
#
# 用法：
#   scripts/cron.sh                  # 一次性评估
#
# 配合 crontab（每 5 天跑一次，匹配 holding_bars=5）：
#   5 0 */5 * *  /path/to/gotrader/scripts/cron.sh >> /path/to/gotrader/logs/cron.log 2>&1
#
# 触发时间怎么定（别信"UTC 00:00 切日线"的直觉）：
#   - OKX 的 bar=1D 按 UTC+8 00:00 切，不是 UTC 00:00。
#     实测：ts=1796140800000 那根是 2026-12-01 16:00 UTC = 北京 12-02 00:00 开，
#     北京 12-03 00:00 收盘后才 confirm=1。要 UTC 切分得用 bar=1Dutc。
#   - crontab 按系统时区解释。本机是 CST+0800，所以上面那行 = 北京 00:05，
#     正好是日线收盘后 5 分钟。若部署在 UTC 机器上，同一行要改成 5 16 */5 * *。
#   - 早于收盘触发也不会出错（fetchKlines 会丢掉 confirm!=1 的未收盘 K 线），
#     但决策会被推迟到下一次触发，等于持仓期翻倍。
#   - 自己换算清楚，错过一次 = 晚一个周期调仓，不致命但烦。
set -euo pipefail

ROOT="$(cd "$(dirname "$0")/.." && pwd)"
cd "$ROOT"

BIN="$ROOT/bin/gotrader"
CFG="$ROOT/config.yaml"
LOG_FILE="$ROOT/logs/cron-$(date +%Y%m%d).log"

mkdir -p "$ROOT/logs"

# 前置检查 1：二进制
if [[ ! -x "$BIN" ]]; then
    echo "[$(date '+%F %T')] FATAL: $BIN 不存在，先 go build -o bin/gotrader ./cmd/gotrader" >&2
    exit 1
fi

# 前置检查 2：配置
if [[ ! -f "$CFG" ]]; then
    echo "[$(date '+%F %T')] FATAL: $CFG 不存在" >&2
    exit 1
fi

# 前置检查 3：实盘护栏（同 run.sh 的规则）
if grep -E "^\s*live:\s*true\b" "$CFG" >/dev/null 2>&1; then
    echo "[$(date '+%F %T')] BLOCKED: 配置里 live: true。cron 拒绝触发实盘。" >&2
    echo "  要跑实盘 cron，手动启用：在本脚本里注释掉这段检查后再加 crontab。" >&2
    exit 1
fi

echo "[$(date '+%F %T')] ▶ oneshot 启动"

# 一次性评估。日志附加写入今日 cron 日志。
"$BIN" -config "$CFG" -oneshot >>"$LOG_FILE" 2>&1
RC=$?

if [[ $RC -eq 0 ]]; then
    echo "[$(date '+%F %T')] ✅ oneshot 完成 (rc=0)，日志：$LOG_FILE"
else
    echo "[$(date '+%F %T')] ❌ oneshot 失败 (rc=$RC)，看日志：tail -50 $LOG_FILE" >&2
    exit $RC
fi
