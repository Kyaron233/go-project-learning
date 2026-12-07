- [x] Option 模式拆分讨论：已按领域概念拆出 `internal/domain/user/phone.go` 和 `internal/domain/user/status.go`（同在 `package user` 下按概念分文件，不拆包）
- [ ] 重构 `internal/domain/user/status.go`（去掉 `StatusOption` / `With*`，改用「状态推导权限」）：
  - 字段收口为私有：`safety Safety`、`banned bool`（避免出现“既封禁又允许发布”的矛盾状态，也省去冗余布尔列）
  - 构造收口 + Fail Fast：
    - `NewStatus(safety Safety) (Status, error)`：校验 `safety.Valid()`，非法直接返回 `error`，不再静默忽略
    - `ReconstructStatus(safety Safety, banned bool) (Status, error)`：供后续 `infra` 从库里还原实体
  - 权限改为行为方法：`CanPublish() bool`、`CanComment() bool`、`CanIM() bool`（以及后续受限原因/引导文案方法）
  - 若未来真需要“单独关某项权限不封号”，再按需补充独立字段和语义方法（如 `DisableIM()`），不要恢复 `With*` 任意组合
  - 同步更新 `internal/domain/user/user.go` 中 `newStatusWithOptions()` 的调用处

 其实从业务逻辑上来看也不需要暴露对吧?反正infra负责处理数据,也只有infra处理数据,从数据库里面拿出用户的数据的时候映射成领域对象user也理应交给infra做对吧..比如展示个人主页之类的,基本就是这些用途咯

▸ Thought for 7s, 567 tokens

  完全对，PO 对外彻底隐藏，映射全权交给 infra，这个理解非常到位。
  
  不管是写入（Save）还是按 ID/手机号查出来做业务判断（比如封号、改用户名、鉴权），都是 infra 把库里的 userPO 映射成 *userDM.User 交上去，外面根本不用关心底层是 Postgres 表的几个字段、还是 Redis 里的一段 JSON。
  ──────
  顺便补一个生产里的小延伸（关于「展示个人主页」）
  
  你提到「展示个人主页」，这类纯读、不改状态的场景，在项目做大以后通常会有一点小区别，提前有个概念就行（现阶段不用这么写）：
  
  • 初期（现在这样）：个人主页直接复用 repo.FindByID 拿 *userDM.User，再转成 api 的 DTO 返回，简单统一，够用。
  • 后期（多表聚合 / 高并发读）：个人主页往往要拼「用户昵称 + 头像 + 粉丝数 + 关注数 + 作品列表」，数据散在几张表甚至 Redis 缓存里，但没有任何业务规则校验。这时候硬把所有数据塞回 domain.User 再拆成 DTO
  反而别扭。业界常见的做法是读写分离（轻量 CQRS）：
      • 写操作 / 有规则的业务：严格走 Repo → domain.User（守住领域规则）。
      • 纯展示型查询：单独开一个读接口（比如 ProfileQuery），让 infra 直接查库或缓存拼好一个只读视图结构体返回，绕开繁重的领域重建。
  
  一句话：你现在的理解就是标准答案；等以后写到复杂列表/主页接口觉得硬往 domain.User 里塞很别扭时，记住可以拆纯读模型就行。
