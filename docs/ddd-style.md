我为什么会觉得只能一个文件夹呢.....

internal/
├── domain/                  # 【领域层】最内层，零外部框架依赖（不碰 gin、不碰 gorm）
│   └── user/                # 按业务领域聚合（如用户域）
│       ├── dp.go            # 拆出原 DP/register.go 里的 Phone, Carrier, Username 及其校验逻辑
│       ├── entity.go        # User 实体/聚合根（包含 ID, Phone, Username 等状态与行为方法）
│       └── repository.go    # 仓储接口定义（如 Save(ctx, *User) error，只写 interface）
│
├── usecase/                 # 【用例层 / 应用层】编排业务流程（对应 DDD 的 application 层）
│   └── user/                # package user（与 domain/user 同名不同包）
│       └── register.go      # 原 DP/register.go 的业务流程搬到这里（接收 Command，调用 domain 和 repo）
│
├── infrastructure/          # 【基础设施层】实现 domain 里的接口
│   └── persistence/
│       └── user_repo.go     # GORM / SQL 具体数据库实现（PO 模型转换也放这里）
│
└── interfaces/              # 【接口适配层】替代原来的 api/ 目录，专门处理外部协议
    └── http/
        ├── dto/
        │   └── user.go      # 原 RegisterForm 搬到这里（带 form/json/binding 标签的请求/响应结构体）
        ├── response/
        │   └── response.go  # 统一响应信封（Result, Success, Fail）
        └── signup.go        # 原 api/signup.go 搬到这里（Gin Handler，负责参数绑定、调 app 层、返回 response）

---

## 包归属与多模块扩展规范

### 1. 包名归属（一个目录一个包）
- `internal/usecase/user/register.go` 属于 `package user`。
- 后续新增业务模块（例如视频服务）按同样方式横向扩展：
  - `internal/domain/video/` → `package video`
  - `internal/usecase/video/`（如 `upload.go`、`publish.go`）→ `package video`

### 2. 跨层同名包导入别名约定
由于 `domain/user` 和 `usecase/user` 的包名同为 `user`，在同一文件同时引用时，使用**全小写**的包别名区分（符合 Go 社区与 linter 规范）：

```go
import (
    userdomain "yourmod/internal/domain/user"
    useruc     "yourmod/internal/usecase/user"
)
```

- 在 `usecase/user` 内部引用领域层时，将领域包别名为 `userdomain`（或 `domainuser`）。
- 在接口层（`api` / `interfaces`）引用用例层时，将用例包别名为 `useruc`（同理视频服务为 `videouc`、`videodomain`）。

### 3. 跨领域编排原则
- 当某个用例需要跨多个领域时（例如 `usecase/video` 发布视频前需要校验用户状态），直接依赖对应领域的 `domain` 包或其 Repository 接口（如 `userdomain.Repository`）。
- **避免 `usecase` 之间互相调用**，防止用例层出现循环依赖或耦合过重。
