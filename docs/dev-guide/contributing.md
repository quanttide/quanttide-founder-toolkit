# 开发与测试

改任何一侧，先跑通两侧的门禁。

## 工具链

```{tab-set}

:::{tab-item} Dart
:sync: dart

~~~sh
cd packages/dart
dart pub get
dart analyze
dart format --set-exit-if-changed --output=none .
dart test
~~~

:::

:::{tab-item} Rust
:sync: rust

~~~sh
cd packages/rust
cargo build
cargo fmt --check
cargo clippy --all-targets
cargo test
~~~

:::

:::{tab-item} Go
:sync: go

~~~sh
cd packages/go
go build ./...
go vet ./...
go test ./...
~~~

:::
```

## 测试布局

- Dart：`test/quanttide_founder_test.dart`，骨架冒烟——导出版本号非空
- Rust：`tests/smoke.rs` 骨架冒烟；`tests/skill.rs` 测 `agent::skill` 的注册、装盘、锁文件与状态比对，临时目录用 `tempfile` 现场搭
- Go：`quanttidefounder_test.go`，骨架冒烟——导出版本号非空

## 提交

提交信息用 Conventional Commits（`feat` / `fix` / `docs` / `test` / `refactor` / `chore`），单次提交独立完整、验证后再提交；子模块操作前先回到 main。仓库级规范见主仓库 `AGENTS.md`。
