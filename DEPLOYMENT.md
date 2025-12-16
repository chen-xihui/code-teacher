# 代码学习平台部署指南

本指南将帮助您将代码学习平台部署到生产环境。

## 系统要求

### 硬件要求
- CPU：至少2核
- 内存：至少4GB
- 存储空间：至少20GB（用于Docker镜像和应用数据）

### 软件要求
- 操作系统：Linux (推荐Ubuntu 20.04+)、macOS或Windows
- Docker 20.10+（用于实践环境功能）
- Docker Compose（可选，用于容器化部署）

## 部署方式

### 1. 手动部署

#### 前端部署

1. **构建生产版本**
   ```bash
   cd frontend
   npm install
   npm run build
   ```

2. **配置Web服务器**
   - 使用Nginx或Apache作为Web服务器
   - 配置静态文件服务指向`frontend/dist`目录
   - 配置反向代理指向后端API

   **Nginx配置示例**：
   ```nginx
   server {
       listen 80;
       server_name your-domain.com;

       location / {
           root /path/to/code-teacher/frontend/dist;
           index index.html;
           try_files $uri $uri/ /index.html;
       }

       location /api {
           proxy_pass http://localhost:8080;
           proxy_http_version 1.1;
           proxy_set_header Upgrade $http_upgrade;
           proxy_set_header Connection 'upgrade';
           proxy_set_header Host $host;
           proxy_cache_bypass $http_upgrade;
       }
   }
   ```

#### 后端部署

1. **编译后端**
   ```bash
   cd backend
   go mod download
   go build -o code-teacher-backend
   ```

2. **配置环境变量**
   创建`.env`文件：
   ```
   PORT=8080
   DOCKER_API_VERSION=1.41
   LOG_LEVEL=info
   ```

3. **运行后端服务**
   ```bash
   ./code-teacher-backend
   ```

   或使用systemd管理服务：
   ```bash
   # 创建systemd服务文件
   sudo nano /etc/systemd/system/code-teacher-backend.service
   ```

   服务文件内容：
   ```ini
   [Unit]
   Description=Code Teacher Backend
   After=network.target docker.service
   Requires=docker.service

   [Service]
   Type=simple
   User=your-user
   WorkingDirectory=/path/to/code-teacher/backend
   ExecStart=/path/to/code-teacher/backend/code-teacher-backend
   Restart=on-failure
   EnvironmentFile=/path/to/code-teacher/backend/.env

   [Install]
   WantedBy=multi-user.target
   ```

   启动并启用服务：
   ```bash
   sudo systemctl daemon-reload
   sudo systemctl start code-teacher-backend
   sudo systemctl enable code-teacher-backend
   ```

### 2. Docker Compose部署（推荐）

1. **创建Docker Compose文件**
   在项目根目录创建`docker-compose.yml`：
   ```yaml
   version: '3.8'

   services:
     frontend:
       build:
         context: ./frontend
         dockerfile: Dockerfile
       ports:
         - "80:80"
       depends_on:
         - backend

     backend:
       build:
         context: ./backend
         dockerfile: Dockerfile
       ports:
         - "8080:8080"
       volumes:
         - /var/run/docker.sock:/var/run/docker.sock
       environment:
         - PORT=8080
         - DOCKER_API_VERSION=1.41
         - LOG_LEVEL=info
   ```

2. **创建Dockerfile**

   **前端Dockerfile** (`frontend/Dockerfile`)：
   ```dockerfile
   # 构建阶段
   FROM node:18-alpine AS build
   WORKDIR /app
   COPY package*.json ./
   RUN npm install
   COPY . .
   RUN npm run build

   # 生产阶段
   FROM nginx:alpine
   COPY --from=build /app/dist /usr/share/nginx/html
   COPY nginx.conf /etc/nginx/conf.d/default.conf
   EXPOSE 80
   CMD ["nginx", "-g", "daemon off;"]
   ```

   **前端Nginx配置** (`frontend/nginx.conf`)：
   ```nginx
   server {
       listen 80;
       server_name localhost;

       location / {
           root /usr/share/nginx/html;
           index index.html;
           try_files $uri $uri/ /index.html;
       }

       location /api {
           proxy_pass http://backend:8080;
           proxy_http_version 1.1;
           proxy_set_header Upgrade $http_upgrade;
           proxy_set_header Connection 'upgrade';
           proxy_set_header Host $host;
           proxy_cache_bypass $http_upgrade;
       }
   }
   ```

   **后端Dockerfile** (`backend/Dockerfile`)：
   ```dockerfile
   FROM golang:1.24-alpine AS build
   WORKDIR /app
   COPY go.mod go.sum ./
   RUN go mod download
   COPY . .
   RUN go build -o code-teacher-backend

   FROM alpine:latest
   WORKDIR /app
   COPY --from=build /app/code-teacher-backend .
   COPY .env .
   EXPOSE 8080
   VOLUME /var/run/docker.sock:/var/run/docker.sock
   CMD ["./code-teacher-backend"]
   ```

3. **构建并运行容器**
   ```bash
   docker-compose up -d
   ```

## 配置说明

### 环境变量

#### 前端环境变量
- `VITE_API_BASE_URL`：后端API基础URL（默认为`/api`）

#### 后端环境变量
- `PORT`：服务端口（默认为`8080`）
- `DOCKER_API_VERSION`：Docker API版本（默认为`1.41`）
- `LOG_LEVEL`：日志级别（可选值：`debug`、`info`、`warn`、`error`）
- `JWT_SECRET`：JWT密钥（用于用户认证，可选）

### 安全配置

1. **启用HTTPS**
   - 使用Let's Encrypt获取SSL证书
   - 配置Web服务器支持HTTPS

2. **限制Docker权限**
   - 确保后端服务具有适当的Docker权限
   - 考虑使用Docker用户组替代root用户

3. **API访问控制**
   - 实现API密钥或JWT认证
   - 配置CORS策略限制允许的来源

## 故障排查

### 常见问题

1. **实践环境无法创建**
   - 检查Docker服务是否正在运行
   - 确认后端服务具有访问Docker的权限
   - 查看后端日志获取详细错误信息

2. **前端无法连接到后端**
   - 检查后端服务是否正在运行
   - 验证反向代理配置是否正确
   - 检查CORS设置是否允许前端访问

3. **终端连接失败**
   - 检查WebSocket连接是否正常
   - 验证防火墙设置是否允许WebSocket流量
   - 查看浏览器控制台获取详细错误信息

### 日志查看

- **前端日志**：查看浏览器控制台
- **后端日志**：
  ```bash
  # 手动部署
  tail -f /path/to/code-teacher/backend/logs/app.log

  # Docker部署
  docker-compose logs -f backend
  ```

## 更新应用

### 手动部署更新

1. **更新代码**
   ```bash
   git pull
   ```

2. **重新构建前端**
   ```bash
   cd frontend
   npm install
   npm run build
   ```

3. **重新构建并运行后端**
   ```bash
   cd backend
   go build -o code-teacher-backend
   sudo systemctl restart code-teacher-backend
   ```

### Docker Compose更新

```bash
docker-compose pull
Docker-compose up -d
```

## 监控与维护

1. **监控Docker容器**
   ```bash
   docker stats
   ```

2. **清理未使用的Docker资源**
   ```bash
   docker system prune -f
   ```

3. **备份数据**
   - 定期备份用户数据和学习进度
   - 备份Docker镜像和容器配置

## 版本控制

- 前端版本：在`frontend/package.json`中定义
- 后端版本：在`backend/go.mod`中定义

## 联系与支持

如有问题或建议，请通过以下方式联系：
- GitHub Issues：[项目仓库链接]
- 电子邮件：[your-email@example.com]

---

感谢您使用代码学习平台！
