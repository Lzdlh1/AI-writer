#!/bin/bash
# 请将此文件上传到你的服务器 /root/aiwriter 目录下运行！

echo "1. 赋予核心程序执行权限..."
chmod +x /root/aiwriter/aiwriter

echo "2. 正在为你创建 systemd 服务器常驻进程配置..."
cat << 'EOF' > /etc/systemd/system/aiwriter.service
[Unit]
Description=AI Writer Backend Service
After=network.target

[Service]
Type=simple
Restart=always
RestartSec=3
WorkingDirectory=/root/aiwriter
ExecStart=/root/aiwriter/aiwriter

[Install]
WantedBy=multi-user.target
EOF

echo "3. 启动后台服务并设置为开机自启..."
systemctl daemon-reload
systemctl enable aiwriter
systemctl start aiwriter

echo "4. 服务启动完毕！你可以使用 systemctl status aiwriter 查看是否正常运行（按 q 退出）。"
