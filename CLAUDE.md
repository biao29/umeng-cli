# umeng-cli

友盟 (Umeng) 移动分析 Open API CLI 工具。

## 技术栈
- Go + Cobra CLI 框架
- charmbracelet/lipgloss 终端样式
- HMAC-SHA1 签名认证（非 Bearer Token）

## 常用命令
```bash
make build          # 编译到 bin/umeng
make test           # 运行测试
make vet            # 静态分析
make release-dry    # goreleaser 本地验证
make tag V=0.1.0    # 打 tag 发版
```

## 项目结构
- `cmd/umeng/` — 入口
- `internal/api/` — HTTP 客户端 + HMAC-SHA1 签名 + 10 个 API 方法
- `internal/auth/` — 凭证解析 (flag > env > config)
- `internal/commands/` — 所有 CLI 命令
- `internal/config/` — 分层配置 (~/.config/umeng/config.yaml)
- `internal/output/` — 多格式输出 (styled/json/quiet/md/count)
- `internal/harness/` — AI Agent 检测 (Claude Code)
- `internal/models/` — API 响应结构体
- `internal/dateutil/` — 日期解析 (today/yesterday/-7d)
- `internal/cache/` — App 名称缓存

## 签名算法
1. 签名路径: `param2/1/com.umeng.uapp/{method}/{apiKey}`
2. 参数按 key 排序，拼接 key+value
3. 签名字符串 = path + 排序后的参数
4. HMAC-SHA1(apiSecurity, signString) → 大写 hex
5. 作为 `_aop_signature` 参数传入

## 测试
每个核心包都有 `_test.go`。签名测试对照 Python 参考实现验证。
