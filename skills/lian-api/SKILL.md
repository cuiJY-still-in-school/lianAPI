---
name: lian-api
description: "lianAPI - AI 友好的统一 API 网关。用于：调用第三方 API（GitHub、阿里云等）、聚合多个厂商的 API 能力、提供结构化的 API 描述让 AI 知道如何调用。当用户需要调用外部 API、访问 GitHub、阿里云服务、或查询第三方服务时使用。"
homepage: https://github.com/cuiJY-still-in-school/lianAPI
metadata:
  {
    "openclaw":
      {
        "emoji": "🔗",
        "requires": { "bins": ["lian"] },
        "install":
          [
            {
              "id": "github",
              "kind": "command",
              "command": "go install github.com/cuiJY-still-in-school/lianAPI@latest",
              "label": "Install lianAPI",
            },
          ],
      },
  }
---

# lianAPI 🔗

> AI 友好的统一 API 网关

## 功能说明

lianAPI 将各种第三方 API 统一封装，让 AI 能够方便地调用：
- **GitHub**: 仓库管理、Issues、PR、Gists 等
- **阿里云**: OSS、SMS 等（即将支持）
- **更多厂商**: 持续扩展中

## 使用方式

1. **启动服务**: `lian start`
2. **配置 Provider**: `lian configure`
3. **调用 API**: POST http://localhost:1437/api/call

## API 调用格式

```json
{
  "provider": "github",
  "api": "ListRepos",
  "queryParams": {"sort": "updated"}
}
```

## 可用 API

| API | 说明 |
|-----|------|
| ListRepos | 列出用户仓库 |
| GetRepo | 获取仓库信息 |
| ListIssues | 列出 Issues |
| CreateIssue | 创建 Issue |
| ListPullRequests | 列出 PR |
| CreatePullRequest | 创建 PR |
| ListGists | 列出 Gists |
| CreateGist | 创建 Gist |
| SearchRepos | 搜索仓库 |
| GetCurrentUser | 获取当前用户 |

## Endpoints

- `POST /api/call` - 调用 API
- `GET /discover` - 发现可用 API
- `GET /providers` - 列出 providers
- `GET /health` - 健康检查

## GitHub

https://github.com/cuiJY-still-in-school/lianAPI
