#!/bin/sh
set -e

while ! getent hosts redis-master >/dev/null 2>&1; do
  sleep 1
done

MASTER_IP=$(getent hosts redis-master | awk '{print $1}')
MY_IP=$(hostname -I 2>/dev/null | awk '{print $1}')
[ -z "$MY_IP" ] && MY_IP=$(getent hosts "$(hostname)" 2>/dev/null | awk '{print $1}')
[ -z "$MY_IP" ] && MY_IP=$(awk '/32 host/ { print i } {i=$2}' /proc/net/fib_trie 2>/dev/null | grep -v ^$ | head -1)
[ -z "$MY_IP" ] && MY_IP="0.0.0.0"

sed "s/redis-master/$MASTER_IP/g" /data/sentinel.conf > /tmp/sentinel.conf

exec redis-sentinel /tmp/sentinel.conf --sentinel announce-ip "$MY_IP"
