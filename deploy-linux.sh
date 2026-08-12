#!/usr/bin/env bash
# FlecBlog Linux 一键部署脚本
# 用法：sudo PUBLIC_HOST=blog.example.com bash deploy-linux.sh
# PUBLIC_HOST 可填写域名或服务器公网 IP，不要包含 http:// 或端口。

set -Eeuo pipefail

if [[ "${EUID}" -ne 0 ]]; then
  echo "请以 root 权限运行：sudo PUBLIC_HOST=<域名或公网IP> bash deploy-linux.sh" >&2
  exit 1
fi

if [[ "$(uname -s)" != "Linux" ]]; then
  echo "此脚本仅适用于 Linux 服务器。" >&2
  exit 1
fi

PROJECT_DIR="$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)"
cd "$PROJECT_DIR"

if ! command -v docker >/dev/null 2>&1 || ! docker compose version >/dev/null 2>&1; then
  if ! command -v curl >/dev/null 2>&1; then
    echo "未检测到 Docker Compose，且系统没有 curl，无法自动安装。" >&2
    exit 1
  fi

  echo "未检测到 Docker Compose，正在运行 Docker 官方安装程序…"
  install_script="$(mktemp)"
  trap 'rm -f "$install_script"' EXIT
  curl -fsSL https://get.docker.com -o "$install_script"
  sh "$install_script"
  rm -f "$install_script"
  trap - EXIT

  if ! docker compose version >/dev/null 2>&1; then
    echo "Docker 安装完成，但未找到 Docker Compose 插件。" >&2
    exit 1
  fi
fi

PUBLIC_HOST="${PUBLIC_HOST:-}"
if [[ -z "$PUBLIC_HOST" ]]; then
  PUBLIC_HOST="$(curl -4fsS --max-time 8 https://api.ipify.org 2>/dev/null || true)"
fi

if [[ -z "$PUBLIC_HOST" ]]; then
  echo "无法自动获取公网 IP。请指定 PUBLIC_HOST，例如：" >&2
  echo "sudo PUBLIC_HOST=blog.example.com bash deploy-linux.sh" >&2
  exit 1
fi

# API 必须使用浏览器能访问到的公网地址，不能写 Docker 内部服务名。
API_URL="${API_URL:-http://${PUBLIC_HOST}:8080/api/v1}"

if [[ ! -f .env ]]; then
  umask 077
  DB_PASSWORD="${DB_PASSWORD:-$(openssl rand -hex 24)}"
  JWT_SECRET="${JWT_SECRET:-$(openssl rand -hex 48)}"
  cat > .env <<EOF
DB_PASSWORD=${DB_PASSWORD}
JWT_SECRET=${JWT_SECRET}
API_URL=${API_URL}
EOF
  echo "已生成 .env（包含新的数据库密码和 JWT 密钥）。请妥善备份该文件。"
else
  echo "检测到已有 .env，将保留现有配置。"
fi

mkdir -p /srv/flecblog

echo "正在构建并启动 FlecBlog 容器…"
docker compose up -d --build --remove-orphans

echo
docker compose ps
echo
echo "部署完成："
echo "  博客前台: http://${PUBLIC_HOST}:3000/"
echo "  管理后台: http://${PUBLIC_HOST}:4000/"
echo "  后端 API: http://${PUBLIC_HOST}:8080/"
echo "  API 文档: http://${PUBLIC_HOST}:8080/swagger/index.html"
echo
echo "请在服务器安全组/防火墙放行 TCP 3000、4000、8080（及 SSH 端口）。"
