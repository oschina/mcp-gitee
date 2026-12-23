# Gitee MCP Server

Gitee MCP 服务器是一个用于 Gitee 的模型上下文协议（Model Context Protocol，MCP）服务器实现。它提供了一系列与 Gitee API 交互的工具，使 AI 助手能够管理仓库、问题、拉取请求等。

[![Install MCP Server](https://cursor.com/deeplink/mcp-install-dark.svg)](https://cursor.com/en/install-mcp?name=gitee&config=eyJ1cmwiOiJodHRwczovL2FwaS5naXRlZS5jb20vbWNwIiwiaGVhZGVycyI6eyJBdXRob3JpemF0aW9uIjoiQmVhcmVyIDx5b3VyIHBlcnNvbmFsIGFjY2VzcyB0b2tlbj4ifX0%3D)

## 功能特点

- 与 Gitee 仓库、Issue、Pull Request 和通知进行交互
- 可配置的 API 基础 URL，支持不同的 Gitee 实例
- 命令行标志，便于配置
- 支持个人、组织和企业操作
- 支持动态启用/禁用工具集

<details>
<summary><b>实战场景：从仓库获取 Issue，实现并创建 Pull Request</b></summary>

1. 获取当前仓库 Issues
![get_repo_issues](./docs/images/get_repo_issues.jpg)
2. 根据 Issue 详情实现编码 & 创建 Pull Request
![implement_issue](./docs/images/implement_issue.jpg)
3. 评论&关闭 Issue
![comment_and_close_issue](./docs/images/comment_and_close_issue.jpg)
</details>

## 安装

Remote MCP Server 无需安装、开箱即用；如需本地（stdio）运行，可在下方任选一种方式。

### Remote MCP Server（推荐）

在宿主的 `mcpServers` 配置节中加入以下配置，并将 `<your personal access token>` 替换为[前往获取](https://gitee.com/profile/personal_access_tokens)的访问令牌：

```json
{
  "mcpServers": {
    "gitee": {
      "url": "https://api.gitee.com/mcp",
      "headers": {
        "Authorization": "Bearer <your personal access token>"
      }
    }
  }
}
```

各客户端（Claude Code、Codex、Cursor、Trae、Cline、Continue、opencode）的配置文件路径与格式，见下文「MCP Hosts 配置」一节的链接文档。

### 本地（stdio）运行

#### 下载预编译二进制

前往 [Releases](https://gitee.com/oschina/mcp-gitee/releases) 下载对应平台的安装包（linux-amd64 / linux-arm / darwin-amd64 / darwin-arm64 / windows-amd64），解压后将 `mcp-gitee` 放入 PATH（Windows 平台可执行文件为 `mcp-gitee.exe`）。

#### 使用 npx

无需安装，启动时自动下载对应平台的预编译二进制：

```json
{
  "mcpServers": {
    "gitee": {
      "command": "npx",
      "args": [
        "-y",
        "@gitee/mcp-gitee@latest"
      ],
      "env": {
        "GITEE_API_BASE": "https://gitee.com/api/v5",
        "GITEE_ACCESS_TOKEN": "<your personal access token>"
      }
    }
  }
}
```

#### 从源代码构建

需要 Go 1.23.0 或更高版本。

1. 克隆仓库：
   ```bash
   git clone https://gitee.com/oschina/mcp-gitee.git
   cd mcp-gitee
   ```

2. 构建项目：
   ```bash
   make build
   ```
   将 ./bin/mcp-gitee 移动至系统环境变量

#### 使用 go install 安装

```bash
go install gitee.com/oschina/mcp-gitee@latest
```

#### 使用已安装的可执行文件

`mcp-gitee` 已加入 PATH 后（通过 Releases、源码构建或 `go install` 安装）：

```json
{
  "mcpServers": {
    "gitee": {
      "command": "mcp-gitee",
      "env": {
        "GITEE_API_BASE": "https://gitee.com/api/v5",
        "GITEE_ACCESS_TOKEN": "<your personal access token>"
      }
    }
  }
}
```

> **Windows 用户注意**：可执行文件必须带 `.exe` 后缀；`command` 中的路径请直接用正斜杠 `/`（Windows 同样接受，且可避免 JSON 反斜杠转义出错）：
>
> ```json
> {
>   "mcpServers": {
>     "gitee": {
>       "command": "C:/Users/<you>/bin/mcp-gitee.exe",
>       "env": {
>         "GITEE_ACCESS_TOKEN": "<your personal access token>"
>       }
>     }
>   }
> }
> ```

## MCP Hosts 配置

<div align="center">
  <a href="docs/install/claude.md" title="Claude"><img src="docs/install/logos/Claude.png" width="80" height="80" style="width:80px;height:80px;object-fit:contain;"></a>
  <a href="docs/install/codex.md" title="Codex"><img src="docs/install/logos/Codex.png" width="80" height="80" style="width:80px;height:80px;object-fit:contain;"></a>
  <a href="docs/install/cursor.md" title="Cursor"><img src="docs/install/logos/Cursor.png" width="80" height="80" style="width:80px;height:80px;object-fit:contain;"></a>
  <a href="docs/install/trae.md" title="Trae"><img src="docs/install/logos/Trae.png" width="80" height="80" style="width:80px;height:80px;object-fit:contain;"></a>
  <a href="docs/install/cline.md" title="Cline"><img src="docs/install/logos/Cline.png" width="80" height="80" style="width:80px;height:80px;object-fit:contain;"></a>
</div>

配置示例：[点击查看更多应用配置](./docs/install/)

- [Claude Code](./docs/install/claude.md)
- [Codex](./docs/install/codex.md)
- [Cursor](./docs/install/cursor.md)
- [Trae](./docs/install/trae.md)
- [Cline](./docs/install/cline.md)
- [Continue](./docs/install/continue.md)
- [opencode](./docs/install/opencode.md)

### 命令行选项

- `--token`：Gitee 访问令牌
- `--api-base`：Gitee API 基础 URL（默认：https://gitee.com/api/v5）
- `--version`：显示版本信息
- `--transport`：传输类型（stdio、sse 或 http，默认：stdio）
- `--address`：启动服务器的主机和端口（默认：localhost:8000）
- `--enabled-toolsets`: 逗号分隔的要启用的工具列表（如果指定，则只启用这些工具）
- `--disabled-toolsets`: 逗号分隔的要禁用的工具列表

### 环境变量

您也可以使用环境变量配置服务器：

- `GITEE_ACCESS_TOKEN`：Gitee 访问令牌
- `GITEE_API_BASE`：Gitee API 基础 URL
- `ENABLED_TOOLSETS`: 逗号分隔的要启用的工具列表
- `DISABLED_TOOLSETS`: 逗号分隔的要禁用的工具列表

### 工具集管理

工具集管理支持两种模式：

1. 启用指定工具（白名单模式）：
   - 使用 `--enabled-toolsets` 参数或 `ENABLED_TOOLSETS` 环境变量
   - 指定后，只有列出的工具会被启用，其他工具都会被禁用
   - 例如：`--enabled-toolsets="update_enterprise_issue,list_enterprise_repositories"`

2. 禁用指定工具（黑名单模式）：
   - 使用 `--disabled-toolsets` 参数或 `DISABLED_TOOLSETS` 环境变量
   - 指定后，列出的工具会被禁用，其他工具保持启用
   - 例如：`--disabled-toolsets="update_enterprise_issue,list_enterprise_repositories"`

注意：
- 如果同时指定了 `enabled-toolsets` 和 `disabled-toolsets`，则 `enabled-toolsets` 优先
- 工具名称区分大小写

### 基于 HTTP 请求头的工具过滤（Per-Request）

使用远程 MCP 服务器（HTTP/SSE 传输）时，可以通过 HTTP 请求头按请求动态过滤可用工具。适用于需要精细控制工具暴露范围而无需重启服务器的场景。

1. **通过请求头启用指定工具（白名单）：**
   - 使用 `X-MCP-Enabled-Tools` 请求头
   - 仅列出的工具会在该请求中被启用
   - 例如：`X-MCP-Enabled-Tools: list_user_repos,get_file_content`

2. **通过请求头禁用指定工具（黑名单）：**
   - 使用 `X-MCP-Disabled-Tools` 请求头
   - 列出的工具会在该请求中被禁用
   - 例如：`X-MCP-Disabled-Tools: create_repo,delete_repo`

**优先级规则：**
- 若同一请求中同时包含 `X-MCP-Enabled-Tools` 和 `X-MCP-Disabled-Tools`，白名单（`X-MCP-Enabled-Tools`）优先
- 工具名称区分大小写

**Cursor/Claude 配置示例：**
```json
{
  "mcpServers": {
    "gitee": {
      "url": "https://api.gitee.com/mcp",
      "headers": {
        "Authorization": "Bearer <your personal access token>",
        "X-MCP-Enabled-Tools": "list_user_repos,get_file_content,list_repo_issues"
      }
    }
  }
}
```

## 许可证

本项目采用 MIT 许可证。有关更多详细信息，请参阅 [LICENSE](LICENSE) 文件。

## 可用工具

服务器提供了各种与 Gitee 交互的工具：

| 工具                          | 类别           | 描述               |
|-----------------------------|--------------|------------------|
| **list_user_repos**         | 仓库           | 列出用户授权的仓库        |
| **get_file_content**        | 仓库           | 获取仓库中文件的内容       |
| **create_repo**            | 仓库           | 创建仓库（个人、组织或企业） |
| **fork_repository**         | 仓库           | Fork 仓库          |
| **create_release**          | 仓库           | 为仓库创建发行版         |
| **list_releases**           | 仓库           | 列出仓库发行版          |
| **search_open_source_repositories** | 仓库           | 搜索开源仓库           |
| **search_files_by_content** | 仓库           | 在仓库中按内容搜索文件     |
| **compare_branches_tags**   | 仓库           | 对比两个分支、Tag 或提交的差异 |
| **list_repo_pulls**         | Pull Request | 列出仓库中的拉取请求       |
| **merge_pull**              | Pull Request | 合并拉取请求           |
| **create_pull**             | Pull Request | 创建拉取请求           |
| **update_pull**             | Pull Request | 更新拉取请求           |
| **get_pull_detail**         | Pull Request | 获取拉取请求的详细信息      |
| **get_diff_files**          | Pull Request | 获取拉取请求的差异文件      |
| **manage_pull_review**     | Pull Request | 管理拉取请求审查（approve/cancel）及测试状态（test_pass/test_cancel） |
| **create_comment**          | Comment      | 评论 Issue 或拉取请求    |
| **list_comments**           | Comment      | 列出 Issue 或拉取请求的所有评论 |
| **create_issue**            | Issue        | 创建 Issue         |
| **update_issue**            | Issue        | 更新 Issue         |
| **get_repo_issue_detail**   | Issue        | 获取仓库 Issue 的详细信息 |
| **list_repo_issues**        | Issue        | 列出仓库 Issue       |
| **get_user_info**           | 用户           | 获取当前认证用户信息       |
| **search_users**            | 用户           | 搜索用户             |
| **list_user_notifications** | 通知           | 列出用户通知           |

## 贡献

我们欢迎开源社区的贡献！如果您想为这个项目做出贡献，请按照以下指南操作：

1. Fork 这个仓库。
2. 为您的功能或 bug 修复创建一个新分支。
3. 进行更改，并确保代码有良好的文档。
4. 提交一个 pull request，并附上清晰的更改描述。

更多信息，请参阅 [CONTRIBUTING](CONTRIBUTING.md) 文件。
