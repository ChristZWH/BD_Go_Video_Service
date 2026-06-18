# BD Go Video Service

基于 **Go + Gin + Gorm + MySQL** 的视频数据服务，为 Android 短视频客户端提供 Feed 混合流、搜索、推荐等后端 API。

> **设计目标**：将 Android 端 `MockVideoData` 中的 80 条视频 + 6 组图片卡片数据抽离到独立的 Go 后端，支持分页、搜索、视频/图片混排，并为 Python RAG 语义搜索预留接入能力。

---

## 技术栈

| 层 | 技术选型 |
|---|---|
| **Web 框架** | [Gin](https://github.com/gin-gonic/gin) v1.12 |
| **ORM** | [Gorm](https://gorm.io/) v1.31 + MySQL 驱动 |
| **数据库** | MySQL 8.x + InnoDB + utf8mb4 |
| **配置** | [godotenv](https://github.com/joho/godotenv)（.env 环境变量） |
| **RAG 预留** | Python RAG 服务（接口已定义，默认降级到 SQL LIKE） |

---

## 项目架构

```
handler → service → dao → database (Gorm + MySQL)
                  ↘ rag_client (HTTP → Python RAG)  ← 预留
```

**分层原则**：
- `handler` 只做参数解析 + 响应封装，不直接调用 `dao`
- `service` 持有业务逻辑，不依赖 `gin.Context`
- `dao` 只做数据库操作，不含业务判断
- `rag_client` 通过接口注入，service 层不感知具体实现（便于 Mock 测试 & 后续切换）

---

## 目录结构

```
go-video-server/
│
├── main.go                          # 入口：加载配置 → 初始化 DB → 注册路由 → 启动 Gin
├── go.mod / go.sum
│
├── config/
│   └── config.go                    # 配置结构体 + 加载（godotenv）
│
├── internal/
│   ├── model/                       # 数据模型（与数据库表一一对应）
│   │   ├── video.go                 # Video 结构体
│   │   ├── image_card.go            # ImageCard 结构体
│   │   ├── image_url.go             # ImageUrl 子表（图片卡片多图）
│   │   └── recommend_keyword.go     # RecommendKeyword（推荐词）
│   │
│   ├── database/
│   │   ├── database.go              # Gorm MySQL 连接 + 连接池
│   │   └── seed.go                  # 种子数据（80 条视频 + 6 组图片卡 + 28 个推荐词）
│   │
│   ├── dao/                         # 数据访问层
│   │   ├── video_dao.go             # Video 表 CRUD + 分页 + 搜索
│   │   ├── image_card_dao.go        # ImageCard 表 CRUD
│   │   └── keyword_dao.go           # RecommendKeyword 表 CRUD
│   │
│   ├── service/                     # 业务逻辑层
│   │   ├── video_service.go         # 视频：分页、搜索、推荐词匹配
│   │   ├── feed_service.go          # 混合 Feed：Video + ImageCard 混排
│   │   ├── rag_client.go            # RAG 接口定义（预留 Python RAG）
│   │   └── rag_client_default.go    # 默认降级实现（返回错误 → 走 SQL）
│   │
│   ├── handler/                     # HTTP 处理层
│   │   ├── video_handler.go         # 视频 API
│   │   ├── feed_handler.go          # Feed 混排 API
│   │   ├── search_handler.go        # 搜索 + 推荐词 API
│   │   ├── image_card_handler.go    # 图片卡片 API
│   │   └── response.go              # 统一响应格式
│   │
│   ├── router/
│   │   └── router.go                # 路由注册 + 中间件
│   │
│   └── middleware/
│       ├── cors.go                  # CORS 跨域
│       └── logger.go                # 请求日志
│
└── data/seed/                       # 种子数据 JSON（可选，当前硬编码在 seed.go）
```

---

## 快速开始

### 前提条件

- Go 1.26+
- MySQL 8.x

### 1. 创建数据库

```sql
CREATE DATABASE IF NOT EXISTS bd_videoserviceinformation
  CHARACTER SET utf8mb4
  COLLATE utf8mb4_unicode_ci;
```

### 2. 配置环境变量

复制 `.env.example` 为 `.env` 并修改：

```env
DB_HOST=127.0.0.1
DB_PORT=3306
DB_USER=root
DB_PASSWORD=your_password
DB_NAME=bd_videoserviceinformation
SERVER_PORT=8080
RAG_BASE_URL=http://localhost:5000
```

### 3. 安装依赖 & 运行

```bash
# 安装依赖
go mod download

# 启动服务（首次启动会自动建表 + 导入种子数据）
go run main.go
```

看到 `🚀 Go Video Server starting on :8080` 即启动成功。

### 4. 验证

```bash
# 健康检查
curl http://localhost:8080/health

# 获取视频列表
curl http://localhost:8080/api/v1/videos?page=0&pageSize=5

# 获取 Feed 混合流
curl http://localhost:8080/api/v1/feed?page=0&pageSize=5&imageInterval=3

# 搜索视频
curl "http://localhost:8080/api/v1/search?keyword=川菜&page=0&pageSize=20"
```

---

## API 接口

> **Base URL**：`http://<host>:8080/api/v1`

### 路由总览

| 方法 | 路径 | 说明 |
|------|------|------|
| GET | `/health` | 健康检查 |
| GET | `/api/v1/videos` | 视频列表（分页） |
| GET | `/api/v1/videos/:id` | 视频详情 |
| GET | `/api/v1/feed` | **Feed 混合流**（视频 + 图片卡片混排） |
| GET | `/api/v1/search` | 搜索视频 |
| GET | `/api/v1/recommend/popular` | 全局热门推荐词 |
| GET | `/api/v1/recommend/:videoId` | 当前视频相关推荐词 |
| GET | `/api/v1/imagecards` | 图片卡片列表 |

### 统一响应格式

```json
{
  "code": 0,
  "message": "success",
  "data": {}
}
```

| code | 含义 |
|------|------|
| 0 | 成功 |
| 400 | 参数错误 |
| 404 | 资源不存在 |
| 500 | 服务端错误 |

### 示例：Feed 混合流响应

```json
{
  "code": 0,
  "message": "success",
  "data": {
    "items": [
      { "type": "video", "data": { "id": 1, "title": "大兔子先生的奇幻冒险之旅", "..." : "..." } },
      { "type": "video", "data": { "id": 2, "title": "大象的梦想 - 动画短片", "..." : "..." } },
      { "type": "video", "data": { "id": 3, "title": "熊熊燃烧的激情岁月", "..." : "..." } },
      { "type": "image_card", "data": { "id": 1, "title": "推荐图集 1 (3图)", "imageUrls": ["..."], "imageCount": 3 } },
      { "type": "video", "data": { "id": 4, "title": "更大规模的逃脱计划行动", "..." : "..." } },
      { "type": "video", "data": { "id": 5, "title": "欢乐时光无限精彩剪辑", "..." : "..." } }
    ],
    "currentPage": 0,
    "hasMore": true
  }
}
```

---

## 数据库表设计

| 表名 | 说明 | 数据量 |
|------|------|--------|
| `videos` | 视频数据 | 80 条（种子） |
| `image_cards` | 图片卡片 | 6 组（种子） |
| `image_urls` | 卡片图片 URL（子表） | 18 条（每组 3 张） |
| `recommend_keywords` | 推荐词 | 28 个（种子） |

### 表关系

```
videos (1) ──< recommend_keywords >── (N) keywords
                    (多对多关联，video_id 可 NULL = 全局词)

image_urls >── image_cards
    (card_id 外键，ON DELETE CASCADE)
```

---

## Android 端对接要点

### 改造范围（最小改动）

| 文件 | 改动 |
|------|------|
| `Video.java` | `videoId` 从 `String` → `long` |
| `ImageCard.java` | `cardId` 从 `String` → `long` |
| `FeedItem.java` | **新增** — 统一包装类 `{type, data}` |
| `ApiService.java` | **新增** — Retrofit 接口定义 |
| `VideoRepositoryImpl.java` | 优先网络请求 → 失败降级 `MockVideoData` |

### 降级策略

```
网络请求 → 成功 → 使用服务端数据
         → 失败 → 降级 MockVideoData（本地 Mock 保留不删除）
```

---

## Python RAG 预留

Go 服务定义了 `RAGClient` 接口，当前使用 `DefaultRAGClient`（返回错误 → 降级 SQL LIKE）。后续接入 Python RAG 时只需：

1. 实现 `HTTPRAGClient`（HTTP 调用 Python RAG）
2. 替换 `main.go` 中 `ragClient` 的注入
3. `service` 层代码 **零修改**

Python RAG 预期接口：

| 接口 | 方法 | 说明 |
|------|------|------|
| `/search` | POST | 语义搜索 `{"query":"川菜","top_k":20}` |
| `/recommend` | POST | 推荐词 `{"title":"美食探店..."}` |
| `/health` | GET | 健康检查 |
| `/admin/rebuild_index` | POST | 重建索引 |

---

## 开发进度

- [x] Phase 1 — 项目骨架（Gin + Gorm + MySQL + health 端点）
- [x] Phase 2 — 数据层（模型 + DAO + 种子数据 80 条视频）
- [x] Phase 3 — 业务层 + API（Feed 混排 / 搜索 / 推荐词）
- [x] Phase 4 — RAG 接口预留（双路召回降级逻辑）
- [ ] Phase 5 — Android 端对接（Retrofit + 数据适配 + 联调）
- [ ] Phase 6 — Docker Compose 部署编排
- [ ] Phase 7 — Python RAG 服务接入

---

## License

MIT
