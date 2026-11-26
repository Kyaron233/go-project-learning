我为什么会觉得只能一个文件夹呢.....

internal/
├── domain/                  # 【领域层】最内层，零外部框架依赖（不碰 gin、不碰 gorm）
│   └── user/                # 按业务领域聚合（如用户域）
│       ├── dp.go            # 拆出原 DP/register.go 里的 Phone, Carrier, Username 及其校验逻辑
│       ├── entity.go        # User 实体/聚合根（包含 ID, Phone, Username 等状态与行为方法）
│       └── repository.go    # 仓储接口定义（如 Save(ctx, *User) error，只写 interface）
│
├── application/             # 【应用层】编排业务流程（用例层）
│   └── user/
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
