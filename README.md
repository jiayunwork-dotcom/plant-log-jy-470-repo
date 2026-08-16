# plant-log — 养护日记与浇水提醒内核

离线 CLI：读取养护日志 CSV，按植物种类浇水周期计算下次浇水日，
并在目标日期前列出需要 / 已逾期浇水的植物，汇总养护历史。

## 用法

```sh
go run . -log example/log.csv -by 2026-08-20
```

参数：

- `-log`：养护日志 CSV 路径（必填）。表头为 `date,plant,action,note`。
- `-by`：目标日期 `YYYY-MM-DD`（默认今天）。

缺参或坏输入会以非零退出码返回受控错误，不会 panic。

## 日志格式

```csv
date,plant,action,note
2026-08-05,多肉,water,窗台首次浇水
2026-08-18,绿萝,mist,喷雾保湿
```

- `plant` 同时作为植物种类键，用于匹配内置浇水周期表。
- `action` 中 `water` / `浇水` 视为浇水事件。

## 内置浇水周期（天）

| 种类  | 周期 |
| ----- | ---- |
| 多肉  | 14   |
| 绿萝  | 3    |
| 龟背竹 | 7    |
| 君子兰 | 10   |
| 其他  | 7（默认） |

## 包结构

- `internal/log`：解析养护日志、按植物分组、取最近浇水日。
- `internal/care`：种类浇水周期表、计算下次浇水日、判断是否需浇水。
- `internal/report`：待浇 / 逾期清单与历史汇总。

## 构建与测试

```sh
export GOTOOLCHAIN=local CGO_ENABLED=0
go vet ./...
go build ./...
go test ./...
```
