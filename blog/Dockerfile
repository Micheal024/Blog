# 多阶段构建 Dockerfile for Nuxt 3

# 阶段 1: 构建阶段
FROM node:20-alpine AS builder

WORKDIR /app

# 复制 package 文件
COPY package*.json ./

# 安装依赖
RUN npm ci

# 复制源代码
COPY . .

# 构建应用
RUN npm run build

# 阶段 2: 运行阶段
FROM node:20-alpine

WORKDIR /app

# Nuxt 的生产运行时已包含在 .output 中，无需复制构建阶段的依赖清单。
COPY --from=builder --chown=node:node /app/.output /app/.output

# 设置环境变量
ENV NODE_ENV=production \
    HOST=0.0.0.0 \
    PORT=3000

# 暴露端口
EXPOSE 3000

USER node

# 启动应用
CMD ["node", ".output/server/index.mjs"]

HEALTHCHECK --interval=30s --timeout=3s --start-period=10s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:3000/ || exit 1
