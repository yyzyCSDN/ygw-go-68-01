基于 Go 实现的机场行李分拣与追踪系统项目，一款机场行李处理服务，完成行李分拣路由、读取点追踪、重分拣、滑槽交接与装机核对。

## 构建

```bash
go build -mod=vendor ./...
```

## 测试与检查

```bash
go test -mod=vendor ./...
go vet -mod=vendor ./...
```

## 运行

```bash
go run -mod=vendor ./cmd/baggage -addr 127.0.0.1:8080 -console web/console.html
```

启动后访问 http://127.0.0.1:8080/console 打开分拣控制台页面，访问
http://127.0.0.1:8080/health 检查服务健康状态。

## Docker

```bash
./build_benzhi_docker.sh ygw-go-68-01 linux/amd64
docker run --rm -p 8080:8080 -e BAGGAGE_ADDR=0.0.0.0:8080 ygw-go-68-01 bash -c "go run -mod=vendor ./cmd/baggage -addr 0.0.0.0:8080 -console web/console.html"
```

## HTTP 接口

- `GET /health` 健康检查
- `GET /console` 分拣控制台页面
- `GET /api/console` 控制台快照
- `GET /api/flights` 航班列表，`POST /api/flights` 登记航班
- `GET /api/segments` 航段列表，`POST /api/segments` 登记航段
- `GET /api/baggage` 行李列表
- `POST /api/checkin` 行李值机
- `POST /api/scan` 读取点扫描
- `POST /api/locate` 单件行李定位
- `POST /api/carousel` 航班转盘调整
- `POST /api/segment` 分拣机航段切换
- `POST /api/reroute` 重分拣判定或标记
- `POST /api/reroute/complete` 重分拣完成
- `POST /api/handoff` 滑槽交接
- `POST /api/recover` 追踪服务恢复

## 示例

```bash
curl -X POST http://127.0.0.1:8080/api/flights -H "Content-Type: application/json" -d '{"Number":"CA101","Carousel":"T1","Segment":1}'
curl -X POST http://127.0.0.1:8080/api/checkin -H "Content-Type: application/json" -d '{"flight":"CA101","tag":"BG-1001"}'
curl -X POST http://127.0.0.1:8080/api/scan
curl -X POST http://127.0.0.1:8080/api/handoff -H "Content-Type: application/json" -d '{"chute":"C2","baggage":["BG-1001"]}'
```
