#!/bin/bash
# 请将此文件上传到你的服务器 /root/zougao 目录下运行！

echo "1. 赋予核心程序执行权限..."
chmod +x /root/zougao/zougao

echo "2. 正在为你创建 systemd 服务器常驻进程配置..."
cat << 'EOF' > /etc/systemd/system/zougao.service
[Unit]
Description=走稿 Backend Service
After=network.target

[Service]
Type=simple
Restart=always
RestartSec=3
WorkingDirectory=/root/zougao
ExecStart=/root/zougao/zougao

[Install]
WantedBy=multi-user.target
EOF

echo "3. 启动后台服务并设置为开机自启..."
systemctl daemon-reload
systemctl enable zougao
systemctl start zougao

echo "4. 服务启动完毕！你可以使用 systemctl status zougao 查看是否正常运行（按 q 退出）。"
