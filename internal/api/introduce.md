## interface 层 (或者叫 api 层也行,我这叫 api)

## 核心定义：负责处理外部请求与系统内部用例之间的协议转换，属于驱动侧（主动调用业务）

## 放什么代码

- 请求入口：HTTP 路由与 Handler（如 signup.go 里的 Gin 处理函数）、gRPC 服务端实现、消息队列消费者（Consumer）、定时任务触发器。
- 输入输出结构（DTO）：请求体（如 RegisterForm）和响应体结构体。
协议级处理：参数反序列化（如 ShouldBindJSON）、基础格式校验、鉴权中间件、将内部错误映射为 HTTP 状态码或业务错误码。
- 依赖与边界：**只调用 usecase 层**；不写业务规则，也不直接操作数据库或调用 infra。
