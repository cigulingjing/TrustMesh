# TrustMesh 目录整理规划

## 当前结论

当前目录已经按 `AGENTS.md` 的模块职责完成整理：

1. Go 核心源代码进入 `src/trustmesh/`，按 gateway、registry、authorization、a2a、config、models 拆分。
2. Python 实验 Agent 进入 `agents/`，Agent1、Agent2 和共享代码分目录管理。
3. 单元测试和端到端 smoke 进入 `tests/`。
4. 本地启动脚本进入 `deploy/scripts/`。
5. 文档进入 `docs/architecture/` 和 `docs/experiments/`。
6. 本地敏感配置路径统一为 `configs/config.yaml`，证书实验目录预留为 `certs/development/`。

## 当前目录职责

| 路径 | 用途 |
| --- | --- |
| `cmd/trustmesh/` | Go Gateway 启动入口 |
| `cmd/demo-client/` | 最小 A2A smoke 客户端 |
| `src/trustmesh/gateway/` | Go Gateway HTTP 路由、A2A executor、授权编排和远端路由 |
| `src/trustmesh/registry/` | Agent Card 构造和 Agent 注册发现输出 |
| `src/trustmesh/authorization/` | 演示授权中心、权限表和审计日志 |
| `src/trustmesh/a2a/` | Go 侧 A2A client adapter |
| `src/trustmesh/config/` | Go Gateway 配置模型和默认端口/URL |
| `src/trustmesh/models/` | Go 侧公共常量和数据模型 |
| `agents/research_agent/` | Python 研发部门实验 Agent |
| `agents/finance_agent/` | Python 财务部门实验 Agent |
| `agents/common/` | Python Agent 共享 A2A、ADK、配置、协议和工具逻辑 |
| `tests/unit/python/` | Python Agent 单元测试 |
| `tests/e2e/` | A2A smoke 和 secret-safe 检查脚本 |
| `deploy/scripts/` | 本地服务启动脚本 |
| `docs/architecture/` | 系统分析、目录规划和架构说明 |
| `docs/experiments/` | 课题研究和实验记录 |
| `configs/` | 本地运行配置目录，敏感配置不提交 |
| `certs/development/` | 本地证书实验目录，私钥不提交 |
| `openspec/` | OpenSpec 规格与变更提案 |

## 已清理内容

| 原路径 | 处理结果 |
| --- | --- |
| `internal/platform/` | 拆分迁移到 `src/trustmesh/*` |
| `trustmesh_agents/` | 拆分迁移到 `agents/*` |
| `tests_python/` | 迁移到 `tests/unit/python/` |
| `scripts/` | 迁移到 `deploy/scripts/` 和 `tests/e2e/` |
| `doc/` | 迁移到 `docs/architecture/` 和 `docs/experiments/` |
| `config/` | 迁移到 `configs/` |
| `main.py` | 已删除，原为 uv 初始化模板 |
| `__pycache__/` | 已清理，可重新生成 |

## 保留说明

| 路径 | 原因 |
| --- | --- |
| `cmd/` | Go 项目常用命令入口目录，保留比塞入 `src/` 更清晰 |
| `.codex/` | 当前 OpenSpec 技能和本地工作流依赖 |
| `.cursor/` | Cursor 命令和 OpenSpec 技能镜像，团队不用 Cursor 时可删除 |
| `.venv/` | 本地 Python 3.14 虚拟环境，已被 `.gitignore` 忽略 |
| `configs/config.yaml` | 本地运行密钥配置，已被 `.gitignore` 忽略 |
| `openspec/changes/add-agent-collaboration/` | Agent 协作与网关变更包，完成评审后归档 |
| `openspec/changes/add-agent-identity/` | Agent 身份认证中心变更包，完成评审后归档 |

## 后续建议

1. 实现 `add-agent-identity` 时，把 PKI 证书和认证逻辑放入 `src/trustmesh/identity/`。
2. 如果授权规则复杂化，再从 `src/trustmesh/authorization/` 拆出 policy engine。
3. 如果 Agent 数量增加，可在 `agents/` 下继续按部门 Agent 拆分。
4. 证书实验文件放入 `certs/development/`，私钥文件必须保持 gitignore。
