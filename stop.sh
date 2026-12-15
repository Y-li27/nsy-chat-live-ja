#!/bin/bash
# replive と bootstrap_rep のプロセスを探して終了する
replive_pid=$(pgrep -f "replive" || true)
bootstrap_rep_pid=$(pgrep -f "bootstrap_rep" || true)
if [ -n "${replive_pid}" ]; then
    echo "replive のプロセスが見つかりました。PID: ${replive_pid}"
    kill -9 ${replive_pid}
    echo "replive を終了しました"
else
    echo "replive のプロセスは見つかりませんでした"
fi
if [ -n "${bootstrap_rep_pid}" ]; then
    echo "bootstrap_rep のプロセスが見つかりました。PID: ${bootstrap_rep_pid}"
    kill ${bootstrap_rep_pid}
    echo "bootstrap_rep を終了しました"
else
    echo "bootstrap_rep のプロセスは見つかりませんでした"
fi
