# Orbital Lidar Control

太空碎片激光测距观测站调度与轨道窗口协调后端，使用 Go 1.26、PostgreSQL 16 和 pgx。系统提供测距站登记、激光器校准、轨道窗口审批、碰撞风险处置、观测任务租约、回波数据幂等接收、审计和后台重试等业务。

核心流程包括“测距站认证 -> 轨道窗口申请 -> 审核 -> 观测任务派发 -> 回波接收 -> 完整性校验 -> 碰撞风险告警 -> 审计追踪”。系统包含协调员、观测员、审核员和管理员等角色，并支持登录、会话撤销、过期处理和权限校验。

```bash
docker compose up -d postgres
go test ./... -count=1
go run ./cmd/server
```

默认数据库连接为 `postgres://orbital:orbital@localhost:5432/orbital_lidar_control?sslmode=disable`，可用 `DATABASE_URL` 覆盖。`GET /healthz` 检查进程，`GET /readyz` 检查 PostgreSQL。开发账号为 `admin / admin123`。
