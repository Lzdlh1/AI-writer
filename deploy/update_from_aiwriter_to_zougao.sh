#!/bin/bash
# =============================================================
# 走稿 (zougao) 服务器迁移脚本
# 作用：将旧部署 aiwriter（旧名称 + 旧 UI）平滑迁移为 zougao（新名称 + 全新 UI）
# 覆盖内容：数据迁移 / systemd 自启服务 / nginx 配置
#
# 用法（服务器上，root 执行）：
#   1. 将本脚本与发布包 zougao-linux-amd64.tar.gz 放在同一目录
#   2. 执行： bash update_from_aiwriter_to_zougao.sh
#
# 注意：
#   - 会保留旧目录 /opt/aiwriter（或 /root/aiwriter）作为备份，确认无误后可手动删除
#   - 若 nginx 有其它自定义配置（域名/HTTPS），请迁移后按需手工合并
# =============================================================
set -e

if [ "$(id -u)" != "0" ]; then
  echo "错误：请使用 root 运行此脚本！"
  exit 1
fi

NEW_DIR=/opt/zougao
OLD_DIR=""
if [ -d /opt/aiwriter ]; then
  OLD_DIR=/opt/aiwriter
elif [ -d /root/aiwriter ]; then
  OLD_DIR=/root/aiwriter
fi

echo "======================================"
echo "  走稿 (zougao) 部署迁移"
echo "======================================"
echo "旧目录: ${OLD_DIR:-（未找到，按全新安装处理）}"
echo "新目录: $NEW_DIR"

# ---------- 1. 停止并禁用旧服务 ----------
echo "[1/6] 停止旧服务 aiwriter ..."
if systemctl is-active --quiet aiwriter; then
  systemctl stop aiwriter
fi
systemctl disable aiwriter 2>/dev/null || true

# ---------- 2. 创建新目录并迁移数据 ----------
echo "[2/6] 迁移数据（数据库/上传文件）..."
mkdir -p "$NEW_DIR"
if [ -n "$OLD_DIR" ] && [ "$OLD_DIR" != "$NEW_DIR" ]; then
  for item in database.db uploads temp.log; do
    # 目标已存在则跳过，避免重跑时用旧备份覆盖新数据
    if [ -e "$OLD_DIR/$item" ] && [ ! -e "$NEW_DIR/$item" ]; then
      echo "  -> 迁移 $item"
      cp -a "$OLD_DIR/$item" "$NEW_DIR/$item"
    fi
  done
else
  echo "  -> 旧目录不存在，跳过数据迁移"
fi

# ---------- 3. 解压发布包 ----------
echo "[3/6] 解压发布包..."
SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
PKG="$SCRIPT_DIR/zougao-linux-amd64.tar.gz"
if [ ! -f "$PKG" ]; then
  echo "错误：未找到 $PKG"
  echo "请将本脚本与发布包放在同一目录后重试。"
  exit 1
fi
tar -xzf "$PKG" -C "$NEW_DIR"
# 包内结构为 zougao + dist + deploy.sh，整理为部署结构
if [ -d "$NEW_DIR/dist" ]; then
  mkdir -p "$NEW_DIR/frontend"
  rm -rf "$NEW_DIR/frontend/dist"
  mv "$NEW_DIR/dist" "$NEW_DIR/frontend/dist"
fi
rm -f "$NEW_DIR/deploy.sh"
chmod +x "$NEW_DIR/zougao"

# ---------- 4. 创建 systemd 自启服务 ----------
echo "[4/6] 创建 systemd 服务 zougao.service ..."
rm -f /etc/systemd/system/aiwriter.service
cat << EOF > /etc/systemd/system/zougao.service
[Unit]
Description=走稿 Backend Service
After=network.target

[Service]
Type=simple
User=root
WorkingDirectory=$NEW_DIR
ExecStart=$NEW_DIR/zougao
Restart=on-failure
RestartSec=5
Environment="LANG=C.UTF-8"

[Install]
WantedBy=multi-user.target
EOF
systemctl daemon-reload
systemctl enable zougao

# ---------- 5. 更新 nginx 配置 ----------
echo "[5/6] 更新 nginx 配置 ..."
if command -v nginx > /dev/null 2>&1 && [ -d /etc/nginx/conf.d ]; then
  rm -f /etc/nginx/conf.d/aiwriter.conf
  cat << 'EOF' > /etc/nginx/conf.d/zougao.conf
server {
    listen 80;
    server_name _;

    root /opt/zougao/frontend/dist;
    index index.html;

    location / {
        try_files $uri $uri/ /index.html;
    }

    location /api/ {
        proxy_pass http://127.0.0.1:5173;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
EOF
  nginx -t && nginx -s reload
else
  echo "  -> 未检测到 nginx，跳过 nginx 配置（服务仍直接监听 5173）"
fi

# ---------- 6. 重启新服务 ----------
echo "[6/6] 启动/重启新服务 zougao ..."
systemctl restart zougao
sleep 2
systemctl status zougao --no-pager | head -n 12 || true

echo ""
echo "======================================"
echo "  迁移完成！"
echo "======================================"
echo "新服务名称: zougao（监听 5173 端口）"
echo "新部署目录: $NEW_DIR"
echo "旧目录保留: ${OLD_DIR:-无}（确认无误后可手动删除）"
echo ""
echo "常用命令:"
echo "  查看日志:   journalctl -u zougao -f"
echo "  重启服务:   systemctl restart zougao"
echo "  接口自检:   curl -s http://127.0.0.1:5173/api/auth/check"
