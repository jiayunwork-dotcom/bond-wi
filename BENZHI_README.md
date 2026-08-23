# bond-wi — Bond 粉碎功指数核算

bond-wi 是粉碎功耗核算命令行工具：给定功指数 Wi、给料与产品 80% 通过粒径 F/P，按 W = Wi·(10/√P − 10/√F) 算出单位功耗 W，并可反演 Wi。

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
