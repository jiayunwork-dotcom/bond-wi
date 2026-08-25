# bond-wi：基于 Go 实现的 Bond 粉碎功指数核算 Web 服务与 CLI

bond-wi 给定功指数 Wi、给料与产品 80% 通过粒径 F/P，通过 HTTP API（POST /api/work、POST /api/invert、POST /api/compare、POST /api/density）和 CLI 子命令按 Bond 第三理论算出单位功耗，支持反演功指数、三种粉碎定律对比及密度换算。

## 构建 / 运行 / 测试

```text
go build ./...
go run . work example/ore-ballmill.json   # 核算 example/ore-ballmill.json
go test ./...
```

## 评测镜像

本目录评测专用文件（勿覆盖项目自带 Dockerfile/README）：

- `benzhi.Dockerfile`
- `build_benzhi_docker.sh`
- `BENZHI_README.md`（本文件）

两种架构都要构建并进容器验证：

```bash
chmod +x build_benzhi_docker.sh
./build_benzhi_docker.sh <image-name> linux/arm64
./build_benzhi_docker.sh <image-name> linux/amd64
docker run -it <image-name>:latest
```
