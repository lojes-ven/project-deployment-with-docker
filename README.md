# project-deployment-with-docker

本项目旨在展示现代化项目结构，以帮助更好的学习系统设计。

## 必要准备

- 了解 docker 基本概念，docker 官方文档：https://docs.docker.com/get-started/introduction/

## 快速开始

在项目根目录下：

```zsh
$ docker compose up --build
```

访问：http://localhost:3000

## 系统结构和技术栈

- **frontend/**: Static React frontend served by Nginx.
- **backend/**: Go API、Gin framework、GORM.
- **compose.yaml**: Docker Compose 
- **.env**: Environment configuration.

## APIs

- `GET /items`: List all todos
- `POST /items`: Create a todo
- `PUT /items/:id`: Update a todo
- `DELETE /items/:id`: Delete a todo
