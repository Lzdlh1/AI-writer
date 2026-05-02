#!/bin/bash
# 安装 Nginx，并为你插入 Nginx 配置

echo "1. 尝试使用常见命令安装 Nginx..."
if command -v yum &> /dev/null; then
    yum install epel-release -y
    yum install nginx -y
elif command -v apt &> /dev/null; then
    apt update && apt install nginx -y
else
    echo "无法识别你的包管理器！请自行手动安装 Nginx。"
    exit 1
fi

echo "2. 配置 Nginx 使 Nginx 接管你的前端网页并且将 /api 路由代理给你的后端程序..."
cat << 'EOF' > /etc/nginx/conf.d/aiwriter.conf
server {
    listen 80;
    server_name _; 

    # 【重要位置】如果前端文件不在这个路径，请修改这一行！
    root /root/aiwriter/dist;
    index index.html;

    # 防止前端刷新时白屏、报错
    location / {
        try_files $uri $uri/ /index.html;
    }

    # API 接口统一转发给保持长驻运行的后端
    location /api/ {
        proxy_pass http://127.0.0.1:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
EOF

echo "3. 设置 Nginx 开机自启动并重启服务使其生效..."
systemctl enable nginx
systemctl start nginx
nginx -s reload

echo "5. 服务器端 Nginx 全部部署完毕！现在你可以尝试在浏览器输入公网IP访问了！"
