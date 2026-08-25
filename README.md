# bond-wi — Bond 粉碎功指数核算

bond-wi 是一个粉碎功耗核算命令行工具：用户在 JSON 规格里给出 Bond 功指数 Wi（kWh/short ton）、给料 80% 通过粒径 F（μm）和产品 80% 通过粒径 P（μm），命令行按第三粉碎理论算出单位功耗：

```
W = Wi · (10/√P − 10/√F)     [kWh/short ton]
```

同时可反演 Wi（由实测功耗反解功指数）、与 Kick / Rittinger 两理论对照、把质量基功耗（kWh/t）按密度转成体积基（kWh/m³）。粒度统一走 μm，也接受 mm 自动换算。

能力边界：只做 Bond 功指数核算这一件事。不做选矿 MES、不做班产工单、不做库存台账；终端沉降速度属于 stokes-set，本仓不算。功耗是离线计算的，不连设备、不采实时数据。

## 用法

一条命令核算 `example/ore-ballmill.json`（中硬矿石球磨数量级：Wi=11.5，F=2000 μm，P=75 μm，W≈10.7 kWh/st，为正且小于 Wi）：

```bash
go run . work example/ore-ballmill.json
```

可选反演 Wi（用规格里 `measured_w_kwh_per_st` 的实测功耗反推功指数）：

```bash
go run . work example/ore-ballmill.json --invert
```

三理论对照（Bond 介于 Kick 与 Rittinger 之间，分命令、不混加）：

```bash
go run . kick example/ore-ballmill.json        # Kick：W = Wi·ln(F/P)
go run . rittinger example/ore-ballmill.json   # Rittinger：W = Wi·(10/P − 10/F)
go run . compare example/ore-ballmill.json     # 三个并列对比
```

密度换算（kWh/t → kWh/m³，需规格里声明 `density_t_per_m3`）：

```bash
go run . density example/ore-ballmill.json --invert
```

查看帮助：`go run . help`；机器可读输出：`go run . work example/ore-ballmill.json --json`。

## 输入规格

JSON 字段为 下划线命名：

```json
{
  "label": "ore ball mill, typical mid-hardness ore",
  "work_index_kwh_per_st": 11.5,
  "feed_80_um": 2000,
  "product_80_um": 75,
  "grain_unit": "um",
  "basis": "mass",
  "density_t_per_m3": 2.65,
  "measured_w_kwh_per_st": 10.7,
  "measured_w_kwh_per_m3": 31.3
}
```

- `work_index_kwh_per_st`、`feed_80_um`、`product_80_um` 必填。
- `grain_unit` 可选：`um`（缺省）或 `mm`，mm 会 ×1000 归一化到 μm。
- `basis` 可选：`mass`（缺省）或 `volume`；`volume` 必须同时给 `density_t_per_m3`。
- `measured_w_kwh_per_st` 供 `work --invert` 使用；`measured_w_kwh_per_m3` 供 `density --invert` 使用。

## 关键约定

- **单位**：F、P 用 μm（mm 输入自动换算）；Wi 与 W 常用 kWh/short ton，报告里同时给出 kWh/tonne；体积基缺省不启用。
- **校验**：Wi≤0、F≤0、P≤0、P>F（产品比给料还粗）一律 error；P=F 是合法边界（无破碎，W=0）。
- **公式**：W = Wi·(10/√P − 10/√F)。根号必须作用在粒径上；写成 10/P 是细磨功耗发散方式的错误，反演 Wi 会一起错。
- **尺度**：Bond 第三理论介于 Kick（ln(F/P)，体积假说）与 Rittinger（10/P−10/F，表面假说）之间，三者为独立子命令，不混加。
- **缩放规则**：P→F 时 W→0；Wi 加倍则 W 加倍；P 变 F 的 1/4 时 √P 减半、10/√P 加倍、W 升高；F 变粗（F 增大）而 P 不变时 W 略增。`work` 输出末尾会附一组单输入扰动核对。
- 粒度单位必须统一：把 μm 错当 mm 会让 √P 差 √1000，测试卡住这一点。

## 构建与测试

```bash
go build ./...
go test ./...
```

纯标准库实现，Go 1.21+。

## 许可

MIT。
