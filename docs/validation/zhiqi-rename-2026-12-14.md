# 项目全量改名记录（2026-12-14）

## 结论

项目已按“破坏性全量改名、不保留旧名、仓库和数据库 schema 都改、历史验证证据同步改写”的决定统一为 **zhiqi / 执契**。当前 CCE 实例已切换到最新代码、schema v11 和新镜像，网关、控制台、管理员登录和 MCP 握手通过。

- 部署源码提交：`ffe4ee8e51bbc7fabbc0fe0fe730d2891694d742`
- Go module：`github.com/xielforever/zhiqi`
- 镜像：`swr.cn-east-2.myhuaweicloud.com/dx_x2era/zhiqi@sha256:0578bf65e5a1580b8d9f84dbf4981d31ffda82fe49d85a0e2c5064f3ed4a95c2`
- CCE Helm：`zhiqi` revision 17；网关 `3/3`、控制台 `1/1`
- PostgreSQL：数据库 `zhiqi`，schema `zhiqi`，`zhiqi.schema_versions` 11 条（v4–v11）
- GitHub：`https://github.com/xielforever/zhiqi`（原地重命名，保留 Issue/PR/Project 历史）

## 代码与路径

- 最新 `main` 基线 `0b0d4fa` 上完成 532 个文件变更；tracked 文件内容和路径中的旧名称均为 0。
- 命令目录统一为 `cmd/zhiqi`、`cmd/zhiqi-connect`、`cmd/zhiqi-catalog` 等；所有 Go import 改为新 module。
- 二进制、`Makefile`、`Dockerfile`、脚本、Helm 模板、workflow 示例全部改用 `zhiqi`。
- 环境变量统一为 `ZHIQI_*`；配置、测试和本地 fixture 同步。
- 控制台、设计系统、历史验收 JSON/Markdown 的文本全部改写为 zhiqi/执契；路径中的旧名称也已重命名。
- 历史截图和图片像素未做 OCR/重绘；其中可能仍显示旧品牌，仅作为历史图像保留。

## 数据库迁移

- 迁移前停止 `zhiqi` 网关和 `zhiqi-console`，确认 `pg_stat_activity` 无应用连接。
- 改名备份：`zhiqi-pre-rename.dump`，124,335 字节，SHA-256 `7db724ca851ff70656f14d67b08cdf120ac0ee88e4b7b7855f43f4f871c0616a`。
- 最新 W4 迁移前备份：`zhiqi-pre-w4.dump`，122,178 字节，SHA-256 `b367a8c5864e5e0cdd294f55048f51bf5a476092b89e22e1a85bced390c23962`。
- 备份保存在本机 Git 忽略目录；不进入提交。
- 在同一数据库中执行 `ALTER SCHEMA`，将原 schema 改为 `zhiqi`；当时没有 resource/native-provider 附加 schema。
- 按新迁移文件重新计算并更新 `zhiqi.schema_versions` 的既有 checksum。
- 旧 schema 的函数体仍保留旧的 schema 限定名；已在 `zhiqi` schema 内用 `pg_get_functiondef` 重写并 `CREATE OR REPLACE`，随后确认 `pg_proc`、view、trigger、constraint、index 中旧 schema 引用均为 0。
- 最新 main 的迁移 8–11 已应用，账本从 7 升到 11；其中 011 通知渠道迁移原本引用了不存在的 `organizations` 表，本次修正为 `authorization_heads(org_id)` 后才可应用。
- 新迁移新增的运行时对象权限已补授：`connector_group_grants`、`connectors(probe_code,archived_at,config_ciphertext)`、`console_logins`、`notification_channels`。
- 新启动检查要求 schema 版本不超过 9、readiness 只接受 4–9；这两个上限已扩到 11，否则网关会在 v11 下启动或 readiness 失败。
- `zhiqi_runtime` 的完整 connector/readiness 条件检查已在运行时角色下返回 true。

## 部署与健康

| 检查 | 结果 |
| --- | --- |
| Helm `zhiqi` | revision 17，`deployed` |
| 网关 Pod | `3/3 Running` |
| 控制台 Pod | `1/1 Running` |
| 前端 `/livez` | 200 |
| `/console/` | 200，标题「执契控制台」 |
| `/readyz`（经前端） | 200 |
| 网关容器内 `zhiqi probe ready` | 退出码 0 |
| 管理员登录 / 控制台 state | 200；连接器「执契 Jenkins 验收」revision 5，enabled |
| MCP initialize | 200；`serverInfo.name=zhiqi`、`serverInfo.title=执契` |
| 数据库旧 schema 引用 | 0 |
| 迁移账本 | 11 条，v11 已应用 |

最新控制台启动时有一次 `connection refused` 竞态日志，随后全部健康、登录和 MCP 冒烟通过；未再重复。

## 仓库

- 目标仓库名 `xielforever/zhiqi` 在改名时可用。
- 仓库原地重命名，保留 Issue、PR 和 Project 历史；旧链接由 GitHub 重定向。
- `.github/project-governance.json` 的 repository URL 已改为新仓库。

## 回退

- 本地保留改名前的 Git 标签 `pre-rename-zhiqi`（指向 `c3901cd`）和迁移前数据库 dump；这些仅在本机 Git 忽略/本地引用中。
- 数据库回退需恢复迁移前 dump 到隔离库，先核对 schema、函数和审计，再决定切换；不能仅靠反向 `ALTER SCHEMA` 处理函数体和新迁移。
- 旧镜像 `c0b4e845-10` 与旧 Helm values 仅能在恢复旧 schema 后使用；不能单独回退镜像。
- GitHub 仓库可改回旧名；Issue/PR 链接会再次重定向。

## 边界

- 历史截图/图片像素没有重新生成，可能显示旧品牌。
- 本地备份、旧镜像、旧 Helm release 记录和回退标签保留用于审计，不属于当前代码名称。
- 本次不改变 Wave 3 的生产批准状态；生产现场验收仍需按 #24/#25 执行。
