# 代码学习平台

一个基于React和Go的交互式代码学习平台，提供结构化学习路径、交互式教程和实践环境。

## 功能特性

### 前端功能
- 📚 **学习路径导航**：以树形结构展示学习内容，支持多级分类
- 📖 **交互式教程**：步骤式教程，支持代码示例和任务提交
- 💻 **实践环境**：基于Docker的实践环境，支持终端交互
- 🎨 **响应式设计**：适配不同屏幕尺寸

### 后端功能
- 🏗️ **环境管理**：Docker容器的创建、启动、停止和删除
- 📝 **任务验证**：用户代码的执行和验证
- 🔄 **WebSocket支持**：实时终端交互

## 技术栈

### 前端
- React 18
- TypeScript
- Vite
- CSS3

### 后端
- Go 1.24
- Gin Web Framework
- Docker SDK for Go
- WebSocket

## 项目结构

```
code-teacher/
├── frontend/              # 前端项目
│   ├── src/              # 源代码
│   │   ├── components/   # React组件
│   │   ├── App.tsx       # 主应用组件
│   │   └── main.tsx      # 应用入口
│   ├── public/           # 静态资源
│   └── package.json      # 前端依赖
├── backend/              # 后端项目
│   ├── api/              # API路由
│   ├── services/         # 业务逻辑
│   ├── models/           # 数据模型
│   └── main.go           # 后端入口
└── README.md             # 项目说明文档
```

## 安装和运行

### 前端安装与运行

```bash
# 进入前端目录
cd frontend

# 安装依赖
npm install

# 开发模式运行
npm run dev

# 构建生产版本
npm run build

# 预览生产版本
npm run preview
```

### 后端安装与运行

```bash
# 进入后端目录
cd backend

# 安装依赖
go mod download

# 运行后端服务
go run main.go
```

## 环境要求

### 前端
- Node.js 16+ 
- npm 8+

### 后端
- Go 1.20+
- Docker (用于实践环境)

## 开发流程

1. 克隆项目：`git clone <repository-url>`
2. 安装前后端依赖
3. 启动前端开发服务器：`npm run dev`
4. 启动后端服务：`go run main.go`
5. 在浏览器中访问：`http://localhost:5173`

## 核心组件说明

### LearningPathNav
学习路径导航组件，以树形结构展示学习内容。

### InteractiveTutorial
交互式教程组件，支持步骤式学习和代码示例。

### PracticeEnvironment
实践环境组件，提供基于Docker的开发环境和终端交互。

## 部署说明

### 前端部署

1. 构建生产版本：`npm run build`
2. 将`dist`目录部署到Web服务器（如Nginx、Apache）
3. 配置反向代理指向后端API

### 后端部署

1. 编译后端：`go build -o code-teacher-backend`
2. 运行可执行文件：`./code-teacher-backend`
3. 确保Docker服务正在运行

## 配置说明

### 前端配置

在`frontend/.env`文件中配置：
- `VITE_API_BASE_URL`：后端API基础URL

### 后端配置

在`backend/.env`文件中配置：
- `PORT`：服务端口
- `DOCKER_API_VERSION`：Docker API版本
- `LOG_LEVEL`：日志级别

## 许可证

MIT License

## 贡献

欢迎提交Issue和Pull Request！
