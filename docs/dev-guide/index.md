# 开发者指南

这组文档面向维护标准库代码的人。当前仓库是骨架：两包的业务代码、示例、测试与包内文档已于 2026-10-17 归档至 `data/archive/toolkit/`，建模范围废弃，现状与依据见 [STATUS.md](../../STATUS.md)。

## 页面导航

- [开发与测试](contributing.md)：工具链门禁、测试布局、提交规范
- [版本与发布](release.md)：版本契约、CHANGELOG 分工、scope 标签发布

## 仓库结构

```text
quanttide-founder-toolkit/
├── docs/                    文档（总述 + 三套文档）
├── packages/
│   ├── dart/                quanttide_founder（Dart 实现，骨架）
│   │   ├── lib/             入口（version 常量）
│   │   └── test/            骨架冒烟
│   └── rust/                quanttide-founder（Rust 实现）
│       ├── src/             lib.rs + agent/（Skill 安装）
│       └── tests/           skill 与 smoke
│   └── go/                  quanttidefounder（Go 实现，骨架）
│       ├── quanttidefounder.go  入口（Version 常量）
│       └── quanttidefounder_test.go  骨架冒烟
└── CHANGELOG.md             各包版本记录的索引
```

## 纪律

- 重建时按各包入口注释的分层添加，不回填归档代码原样
- 提交信息用 Conventional Commits，仓库级规范见主仓库 `AGENTS.md`
