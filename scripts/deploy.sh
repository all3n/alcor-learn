#!/bin/sh
set -eu

if [ ! -f .env ]; then
  echo "缺少 .env。请从 .env.example 创建并设置 JWT 密钥与管理员密码。" >&2
  exit 1
fi

set -a
# shellcheck disable=SC1091
. ./.env
set +a

JWT_SECRET="${ALCOR_AUTH_JWT_SECRET:-}"
ADMIN_PASSWORD="${ALCOR_BOOTSTRAP_ADMIN_PASSWORD:-}"
if [ "$JWT_SECRET" = "replace-with-at-least-32-random-characters" ] || [ "${#JWT_SECRET}" -lt 32 ]; then
  echo "ALCOR_AUTH_JWT_SECRET 必须设置为至少 32 个字符的随机值。" >&2
  exit 1
fi
if [ "$ADMIN_PASSWORD" = "replace-with-a-strong-admin-password" ] || [ "${#ADMIN_PASSWORD}" -lt 12 ]; then
  echo "ALCOR_BOOTSTRAP_ADMIN_PASSWORD 必须设置为至少 12 个字符。" >&2
  exit 1
fi

export ALCOR_BUILD_TIME="$(date -u +%Y-%m-%dT%H:%M:%SZ)"
export ALCOR_COMMIT="$(git rev-parse --short HEAD 2>/dev/null || echo local)"
docker compose up -d --build
docker compose ps
