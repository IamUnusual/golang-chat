# Golang Chat Application

一个基于 Go 1.21 + Gin + GORM 构建的聊天应用，支持后续集成阿里云千问大模型。

## 技术栈

- **Go**: 1.21
- **Web Framework**: Gin
- **ORM**: GORM
- **Database**: PostgreSQL
- **AI Model**: 阿里云千问（后续集成）

## 项目结构

```
golang-chat/
├── cmd/
│   └── main.go              # 应用入口
├── config/
│   └── config.go            # 配置管理
├── models/
│   ├── user.go              # 用户模型
│   ├── message.go           # 消息模型
│   └── conversation.go      # 对话模型
├── handlers/
│   ├── user_handler.go      # 用户处理器
│   ├── message_handler.go   # 消息处理器
│   └── chat_handler.go      # 聊天处理器
├── services/
│   ├── user_service.go      # 用户服务
│   ├── message_service.go   # 消息服务
│   └── chat_service.go      # 聊天服务
├── database/
│   └── db.go                # 数据库连接
├── router/
│   └── router.go            # 路由配置
├── middleware/
│   └── auth.go              # 认证中间件
├── utils/
│   └── response.go          # 响应工具
├── .env                     # 环境配置
├── .env.example             # 环境配置示例
├── go.mod                   # Go 模块依赖
├── go.sum                   # 依赖版本锁定
└── README.md                # 项目说明
```

## 安装

### 前置要求

- Go 1.21 或以上
- PostgreSQL 12 或以上

### 步骤

1. 克隆项目

```bash
git clone https://github.com/IamUnusual/golang-chat.git
cd golang-chat
```

2. 安装依赖

```bash
go mod download
```

3. 配置数据库

```bash
cp .env.example .env
# 编辑 .env，设置数据库连接信息
```

4. 运行应用

```bash
go run cmd/main.go
```

## 主要功能

- ✅ 用户注册和登录
- ✅ 聊天消息发送和接收
- ✅ 对话历史管理
- 🔄 阿里云千问大模型集成（开发中）

## API 端点

### 认证
- `POST /api/auth/register` - 用户注册
- `POST /api/auth/login` - 用户登录

### 用户
- `GET /api/users/profile` - 获取用户信息（需认证）

### 对话
- `POST /api/conversations` - 创建新对话（需认证）
- `GET /api/conversations` - 获取用户对话列表（需认证）
- `GET /api/conversations/:conversation_id` - 获取对话详情（需认证）
- `DELETE /api/conversations/:conversation_id` - 删除对话（需认证）

### 消息
- `POST /api/messages` - 发送消息（需认证）
- `GET /api/messages/conversation/:conversation_id` - 获取对话消息（需认证）

## 许可证

MIT
