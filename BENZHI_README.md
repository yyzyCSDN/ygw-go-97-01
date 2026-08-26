基于 Go 实现的煤炭皮带运输集控系统项目，一款矿山运输控制服务，完成皮带启停联锁、跑偏/撕裂检测、堆料机联动与沿线保护管理。

# CoalConveyorControl

CoalConveyorControl 是煤矿主运皮带系统的集控服务。系统按逆料流顺序组织多级皮带启动，上一级未就绪不放行本级；沿线测点实时上报跑偏与撕裂状态，触发后执行沿线急停并联动堆料机；巡检工就地操作时自动联锁让位；启停与告警全过程写入运行记录，集控台提供概况查询与实时事件推送。

## 构建

```bash
go build -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/server -addr 127.0.0.1:8090 -dir ./data
```

启动后访问 http://127.0.0.1:8090/ 打开集控台页面。

## HTTP 接口

- `GET /healthz` 健康检查
- `GET /api/summary` 集控概况（皮带、线路、急停、堆料机、告警、运行记录）
- `POST /api/line/start` 逆料流启动（body: `{"line":["b1","b2","b3"]}`）
- `POST /api/line/stop` 沿线急停（body: `{"ids":["b1","b2","b3"]}`）
- `POST /api/line/autostop` 自动停机（就地运行皮带自动让位）
- `POST /api/belts/local` 设置就地/远程（body: `{"id":"b1","local":true}`）
- `POST /api/sensors/report` 上报测点（body: `{"belt_id":"b1","sensor_id":"s1","kind":"misaligned"}`）
- `POST /api/trip/reset` 单条皮带急停复位（body: `{"id":"b1"}`）
- `POST /api/recover` 全线恢复（body: `{"ids":["b1","b2","b3"]}`）
- `POST /api/records/rotate` 运行记录轮转
- `GET /api/records` 查询运行记录
- `GET /api/alarms` 查询告警
- `GET /api/events` 查询最近事件
- `GET /ws/console` 实时事件流（SSE）

## 状态机

- 皮带：idle -> starting -> running -> stopping -> idle，急停可随时进入 stopped
- 逆料流：idle -> stage_wait -> stage_run -> all_run -> flush（逐级就绪）
- 急停：armed -> tripped -> reset -> armed
