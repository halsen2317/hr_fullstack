# HR Fullstack — 招聘平台全栈项目

基于 **Go + gRPC + Vue3** 的智能招聘管理平台，为 HR 和候选人提供完整的招聘流程闭环。

## 🏗 项目架构

```
┌──────────────────────┐    ┌──────────────────────┐
│   hr-frontend        │    │   user-frontend      │
│   (Vue3 · Port 3000)  │    │   (Vue3 · Port 3001)  │
│   HR 管理端           │    │   候选人用户端         │
└──────────┬───────────┘    └──────────┬───────────┘
           │ HTTP/REST                │ HTTP/REST
           └──────────┬───────────────┘
                      ▼
           ┌──────────────────────┐
           │   web-gin-service    │
           │   (Gin · Port 8080)   │
           │   HTTP 网关层         │
           │   · JWT 鉴权          │
           │   · 参数校验          │
           │   · 统一响应封装       │
           └──────────┬───────────┘
                      │ gRPC
                      ▼
           ┌──────────────────────┐
           │ logic-grpc-service   │
           │ (gRPC · Port 50051)   │
           │   业务逻辑层           │
           │   · 认证 & JWT        │
           │   · 岗位管理           │
           │   · 候选人档案         │
           │   · OSS 简历上传       │
           │   · 投递系统           │
           │   · Eino AI 对话       │
           └──────────┬───────────┘
                      │
          ┌───────────┼───────────┐
          ▼           ▼           ▼
     ┌─────────┐ ┌────────┐ ┌──────────┐
     │  MySQL  │ │ 阿里云  │ │ AI 大模型 │
     │  8.0+   │ │  OSS   │ │(OpenAI兼容)│
     └─────────┘ └────────┘ └──────────┘
```

## ✨ 核心功能

### HR 管理端
- **岗位管理**：新增、编辑、下架招聘岗位，仅可管理本人创建的岗位
- **候选人台账**：分页查看投递记录、结构化档案、简历下载
- **AI 智能助手**：自然语言查询业务数据（投递统计、岗位热度等），对话持久化

### 候选人端
- **岗位浏览**：免登录浏览全平台公开岗位
- **注册登录**：候选人独立账号体系
- **个人档案**：结构化填写履历信息（姓名、学历、技能、经历等）
- **简历上传**：支持 PDF/DOC/DOCX，前端直传 OSS 私有 Bucket
- **一键投递**：强制校验登录状态 + 档案完整性 + 简历上传，缺一不可

## 🛠 技术栈

| 层级     | 技术                                        |
| -------- | ------------------------------------------- |
| 后端框架 | Go 1.21+, Gin, gRPC, GORM, Viper, Zap       |
| 数据库   | MySQL 8.0（6 张业务表）                       |
| 文件存储 | 阿里云 OSS（私有 Bucket + 签名 URL）          |
| AI 对话  | Eino ChatModel（OpenAI 兼容接口）             |
| HR 前端  | Vue3 + Pinia + Vue Router + Vite + Axios     |
| 用户前端 | Vue3 + Pinia + Vue Router + Vite + Axios     |
| 认证     | JWT (HS256) + bcrypt 密码加密                |
| 通信     | gRPC（Web ↔ Logic 层间通信）                  |

## 📁 项目结构

```
hr_fullstack/
├── logic-grpc-service/        # Go gRPC 业务逻辑服务（Port 50051）
│   ├── main.go                # 服务入口
│   ├── config/                # Viper 配置管理
│   ├── proto/                 # Protobuf 定义 & 生成代码
│   ├── internal/
│   │   ├── model/             # GORM 数据模型（6张表）
│   │   ├── repository/        # 数据库 CRUD 封装
│   │   ├── service/           # 业务逻辑层
│   │   ├── grpc/              # gRPC Server 实现
│   │   ├── auth/              # JWT 生成 & 解析
│   │   ├── oss/               # 阿里云 OSS SDK 封装
│   │   └── ai/                # Eino AI 对话服务
│   └── scripts/               # 数据库初始化脚本
│
├── web-gin-service/           # Go Gin HTTP 网关服务（Port 8080）
│   ├── main.go                # 服务入口
│   ├── config/                # Viper 配置管理
│   ├── proto/                 # Protobuf 定义 & gRPC 客户端
│   ├── internal/
│   │   ├── router/            # Gin 路由分组
│   │   ├── middleware/        # CORS & JWT 鉴权中间件
│   │   ├── handler/           # HTTP Handler（参数校验→gRPC调用）
│   │   ├── grpc/              # gRPC 客户端统一管理
│   │   └── dto/               # 统一响应 & 错误码定义
│
├── hr-frontend/               # HR 管理端前端（Port 3000）
│   └── src/
│       ├── api/               # Axios 封装 & API 模块
│       ├── stores/            # Pinia 状态管理
│       ├── router/            # 路由 & 导航守卫
│       ├── layouts/           # 布局组件
│       └── views/             # 页面（登录/工作台/岗位管理/候选人台账/AI助手）
│
├── user-frontend/             # 候选人用户端前端（Port 3001）
│   └── src/
│       ├── api/               # Axios 封装 & API 模块
│       ├── stores/            # Pinia 状态管理
│       ├── router/            # 路由 & 导航守卫
│       ├── layouts/           # 布局组件
│       └── views/             # 页面（首页/岗位列表/岗位详情/登录注册/个人中心）
│
├── .gitignore
└── README.md
```

## 🚀 快速开始

### 环境要求

| 依赖       | 版本要求        | 用途             |
| ---------- | --------------- | ---------------- |
| Go         | 1.21+           | 后端编译运行     |
| MySQL      | 8.0+            | 数据存储         |
| Node.js    | 18+             | 前端构建运行     |
| 阿里云 OSS | 已注册账号      | 简历文件存储     |
| AI API Key | OpenAI 兼容接口 | HR 智能对话      |

### 1. 数据库初始化

```bash
mysql -u root -p < logic-grpc-service/scripts/init.sql
```

执行后创建 `recruitment` 数据库及 6 张表：`users`、`candidate_profiles`、`jobs`、`resumes`、`job_applications`、`ai_chat_records`

### 2. 配置后端服务

```bash
# logic-grpc-service 配置
cd logic-grpc-service/config/
cp config.example.yaml config.yaml
# 编辑 config.yaml，填入 MySQL密码 / JWT密钥 / OSS密钥 / AI密钥

# web-gin-service 配置
cd ../../web-gin-service/config/
cp config.example.yaml config.yaml
# 编辑 config.yaml，填入 JWT密钥（须与 logic 服务一致）
```

### 3. 启动后端服务

```bash
# 终端 1: 启动 Logic gRPC 服务（必须先启动）
cd logic-grpc-service
go run main.go

# 终端 2: 启动 Web 网关服务
cd web-gin-service
go run main.go
```

### 4. 启动前端

```bash
# 终端 3: HR 管理端 (http://localhost:3000)
cd hr-frontend
npm install
npm run dev

# 终端 4: 候选人端 (http://localhost:3001)
cd user-frontend
npm install
npm run dev
```

### 服务端口一览

| 服务               | 端口  | 访问地址              |
| ------------------ | ----- | --------------------- |
| logic-grpc-service | 50051 | gRPC（内部通信）       |
| web-gin-service    | 8080  | `http://localhost:8080/api/health` |
| hr-frontend        | 3000  | `http://localhost:3000` |
| user-frontend      | 3001  | `http://localhost:3001` |

## 📋 API 路由

```
公开路由（免登录）
  POST /api/auth/register              注册
  POST /api/auth/login                 登录
  GET  /api/jobs                       浏览岗位列表
  GET  /api/jobs/:id                   岗位详情

HR 路由（需 JWT + role=hr）
  POST   /api/hr/jobs                  创建岗位
  PUT    /api/hr/jobs/:id              编辑岗位
  DELETE /api/hr/jobs/:id              下架岗位
  GET    /api/hr/jobs                  查看自己的岗位列表
  GET    /api/hr/applications          投递台账
  POST   /api/hr/ai/chat               AI 问答
  GET    /api/hr/ai/history            AI 历史对话

候选人路由（需 JWT + role=candidate）
  GET  /api/candidate/profile                   获取个人档案
  PUT  /api/candidate/profile                   保存/更新档案
  POST /api/candidate/resume/upload-url         获取 OSS 上传签名 URL
  POST /api/candidate/resume                    保存简历记录
  GET  /api/candidate/resume/:id/download       获取 OSS 下载签名 URL
  GET  /api/candidate/resume                    查询简历信息
  POST /api/candidate/applications              投递岗位
  GET  /api/candidate/applications/check/:job_id 检查是否已投递
```

## 📊 数据库表

| 表名               | 说明            |
| ------------------ | --------------- |
| users              | 用户表（HR & 候选人） |
| candidate_profiles | 候选人结构化档案 |
| jobs               | 招聘岗位表       |
| resumes            | 简历 OSS 元信息  |
| job_applications   | 投递记录表       |
| ai_chat_records    | AI 对话记录表    |

## 🔒 安全设计

- 密码使用 **bcrypt** 加密存储
- JWT HS256 签名，24 小时过期
- OSS Bucket 设为**私有**，通过签名 URL 控制访问
- 简历上传**文件头魔数校验**，防止伪造后缀
- 投递强制三重校验：登录状态 + 档案完整性 + 简历已上传

## ⚙️ 配置文件安全

```
.gitignore 已保护：
  **/config/config.yaml    ← 含密钥的配置文件，不入库
  *.env                    ← 环境变量文件

已提交模板（可安全入库）：
  config/config.example.yaml  ← 不含真实密钥，仅作参考
```

## 🐛 常见问题

| 问题             | 解决方案                                                       |
| ---------------- | -------------------------------------------------------------- |
| OSS 上传失败     | 检查 Bucket 权限是否为「私有」、AccessKey 是否正确              |
| AI 无回复或报错  | 检查 AI API Key 和 base_url 是否正确、账户是否有余额            |
| gRPC 连接失败    | 确认 logic 服务先启动，端口 50051 未被占用                       |
| 数据库连接失败   | 确认 MySQL 已启动，已执行 `scripts/init.sql`                    |
| 投递按钮不显示   | 确认已登录（候选人角色）、档案姓名和电话已填写、简历已上传      |

## 📝 License

MIT
