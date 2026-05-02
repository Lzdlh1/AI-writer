#!/bin/bash
set -e

echo "=== 开始自动部署 AI Writer ==="

TARGET_DIR=/opt/aiwriter

# 1. 复制文件到系统目录
mkdir -p "$TARGET_DIR/frontend/dist"
cp -rf ./dist/* "$TARGET_DIR/frontend/dist/"

# 先停止旧服务，避免覆盖正在运行中的二进制时报 Text file busy
if systemctl is-active --quiet aiwriter; then
  systemctl stop aiwriter
fi

cp ./aiwriter "$TARGET_DIR/aiwriter"
chmod +x "$TARGET_DIR/aiwriter"

# 2. 创建系统服务后台守护进程
cat << SERVICE_EOF > /etc/systemd/system/aiwriter.service
[Unit]
Description=AI Writer Backend Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=/opt/aiwriter
ExecStart=/opt/aiwriter/aiwriter
Restart=on-failure
RestartSec=5
Environment="LANG=C.UTF-8"

[Install]
WantedBy=multi-user.target
SERVICE_EOF

# 3. 重载并重启服务
systemctl daemon-reload
systemctl enable aiwriter
systemctl restart aiwriter

echo "=== 部署已完成 ==="
echo "后端服务已通过 systemd 重启，监听 5173 端口。"
echo "如需查看日志，使用: journalctl -u aiwriter -f"
