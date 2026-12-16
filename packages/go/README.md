# quanttidefounder（Go）

> 当前为骨架：仅保留入口 `quanttidefounder.go`、包元数据与冒烟测试。重建时按 core / memory / fiction 分层添加。

量潮创始人标准库（quanttide-founder-toolkit）的 Go 包，提供面向创始人角色的事务与工具能力。

## 安装

```sh
go get github.com/quanttide/quanttide-founder-toolkit/packages/go
```

## 开发

```sh
go build ./...
go vet ./...
go test ./...
```

## 版本

新版本发布使用人类 tag `go/vX.Y.Z`；release CI 自动创建 `packages/go/vX.Y.Z` 模块别名。

## 许可

Apache License 2.0，详见 [LICENSE](./LICENSE)。
