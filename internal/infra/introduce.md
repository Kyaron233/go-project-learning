## infra包 基础设施

## 核心定义：负责对接数据库、缓存、第三方服务等外部资源，为 domain 和 usecase 定义的抽象接口提供具体技术实现，属于被驱动侧（被业务通过接口调用）

## 放什么代码

- 仓储实现：实现 domain/user/repository.go 里的 Repo 接口（例如用 GORM 或 database/sql 写具体的 SQL 查询与写入）。
- 数据映射对象（PO/DO）与转换逻辑：带 gorm tag 的数据库表结构体，以及 *user.User 与表结构体的互转函数。

- 外部客户端与中间件封装：Redis
缓存实现、消息队列生产者（Producer）、短信/支付等第三方 API 客户端、数据库连接初始化。

- 依赖与边界：导入 domain（实现其接口），由 main.go 组装并注入给 usecase；domain 和 usecase 绝不反向导入 infra。
