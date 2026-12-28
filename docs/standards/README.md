# 编码规范

这里是本仓库编码约定的说明。新增代码和正在修改的代码按这些约定写。旧代码没完全对齐时，当作待清理，不要照着旧写法复制。逻辑和 schema 数据处理按当前需求实现，不为旧数据或旧逻辑保留兼容。

## 索引

| 范围 | 文档 |
|------|------|
| 后端总则 | [backend/README.md](backend/README.md) |
| 后端目录与命名 | [backend/project-structure.md](backend/project-structure.md) |
| 后端字符串 | [backend/style.md](backend/style.md) |
| 后端私有依赖 | [backend/dependency-management.md](backend/dependency-management.md) |
| 后端接口 | [backend/api-handler.md](backend/api-handler.md) |
| 后端业务与事务 | [backend/logic-transaction.md](backend/logic-transaction.md) |
| 后端数据、schema 与 Dao | [backend/data-schema.md](backend/data-schema.md) |
| 后端权限与菜单种子 | [backend/casbin.md](backend/casbin.md) |
| 后端 DTO 与 Mapper | [backend/dto-mapper.md](backend/dto-mapper.md) |
| 后端安全 | [backend/security.md](backend/security.md) |
| 系统架构 | [../ARCHITECTURE.md](../ARCHITECTURE.md) |

## 维护

- 新的跨模块约定写在 `docs/standards/`，并在本索引加一行。
- 一篇文档只讲一个主题。
- 全后端都适用的规则写在 `backend/README.md`，例子和步骤写在对应专题里。
- 注释、日志、接口错误文案使用中文，与现有代码一致。
