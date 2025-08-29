# 🔔 Bark Pusher - 定时推送管理系统

一个基于Go语言开发的Bark推送服务定时任务管理系统，支持Web界面管理和丰富的推送功能。

## ✨ 功能特性

### 🎯 核心功能
- ✅ **定时推送**: 支持设定未来任何时间的推送任务
- ✅ **多设备支持**: 单个任务可推送到多个设备（逗号分隔）  
- ✅ **Web管理界面**: 直观的任务创建、查看、删除界面
- ✅ **自动重试**: 推送失败自动重试，可配置重试次数
- ✅ **实时状态**: 任务状态实时更新（待推送/重试中/已推送）

### 🎵 高级推送功能
- 🎶 **自定义铃声**: 支持自定义推送铃声
- 📂 **分组管理**: 支持任务分组便于管理  
- 📋 **一键复制**: 支持点击推送复制指定内容到剪贴板
- 🔗 **跳转链接**: 支持点击推送跳转到指定URL
- 🖼️ **自定义图标**: 支持自定义推送通知图标
- 📄 **副标题**: 支持标题、副标题、正文的完整消息结构

### 🔧 系统特性
- 🌐 **多API方式**: 自动选择GET/POST方式发送
- 🔄 **容错处理**: 完善的错误处理和重试机制
- ⚙️ **环境配置**: 支持环境变量配置
- 📊 **详细日志**: 完整的操作和错误日志
- 🗄️ **数据持久化**: SQLite数据库存储

## 🚀 快速开始

### 环境要求
- Go 1.24+ 
- SQLite 支持

### 安装部署

1. **克隆项目**
```bash
git clone <your-repo-url>
cd bark-pusher
```

2. **安装依赖**
```bash
go mod tidy
```

3. **配置环境变量**（可选）
```bash
export BARK_BASE_URL="https://your-bark-server.com"
export SERVER_PORT="8090"
export DATABASE_PATH="bark.db"
export LOG_LEVEL="INFO"
```

4. **运行开发环境**
```bash
go run main.go
```

5. **生产环境部署**
```bash
# 构建
CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags "-s -w" -o bark-pusher .

# 运行
./bark-pusher
```

### 访问应用
打开浏览器访问: `http://localhost:8090`

## 🎛️ 配置说明

### 环境变量配置

| 变量名 | 默认值 | 说明 |
|--------|--------|------|
| `BARK_BASE_URL` | `https://bark.860724.xyz` | Bark服务器地址 |
| `SERVER_PORT` | `8090` | Web服务端口 |
| `DATABASE_PATH` | `bark.db` | 数据库文件路径 |
| `LOG_LEVEL` | `INFO` | 日志级别 |

### Bark推送参数

| 参数 | 类型 | 说明 | 示例 |
|------|------|------|------|
| `device_keys` | string | 设备Key，多个用逗号分隔 | `key1,key2,key3` |
| `title` | string | 推送标题 | `重要通知` |
| `subtitle` | string | 副标题（仅单设备有效） | `系统消息` |
| `body` | string | 推送内容 | `您有新的消息` |
| `group` | string | 分组名称 | `工作` `生活` |
| `copy` | string | 复制内容 | `123456` |
| `sound` | string | 铃声文件名 | `alarm.caf` |
| `icon` | string | 图标URL | `https://example.com/icon.png` |
| `url` | string | 跳转链接 | `https://example.com` |

## 📖 API文档

### 任务管理API

#### 获取任务列表
```http
GET /api/tasks
```

#### 创建任务
```http
POST /api/tasks
Content-Type: application/json

{
  "device_keys": "your_device_key",
  "title": "标题",
  "body": "推送内容",
  "push_time": "2025-08-27T15:30:00Z",
  "group": "工作",
  "copy": "复制内容",
  "sound": "alarm.caf",
  "url": "https://example.com"
}
```

#### 更新任务
```http
PUT /api/tasks/:id
Content-Type: application/json
```

#### 删除任务
```http
DELETE /api/tasks/:id
```

## 🏗️ 项目结构

```
bark-pusher/
├── api/              # API路由处理
├── config/           # 配置管理
├── db/              # 数据库连接
├── models/          # 数据模型
├── scheduler/       # 任务调度器
├── templates/       # Web模板
├── main.go          # 程序入口
├── go.mod           # Go模块
└── README.md        # 项目文档
```

## 🛠️ 开发指南

### 数据库迁移
数据库会在启动时自动迁移到最新结构，无需手动操作。

### 任务调度机制
- 调度器每分钟检查一次到期任务
- 支持并发处理多个任务
- 失败任务自动重试（默认最多3次）
- 重试次数和间隔可通过配置调整

### 推送方式选择
- 单设备：使用GET方式（兼容性更好）
- 多设备：自动切换到POST方式
- 支持所有Bark官方参数

## 🐛 故障排除

### 常见问题

1. **推送失败返回403**
   - 检查Bark服务器地址是否正确
   - 确认设备Key是否有效
   - 查看服务器日志获取详细错误信息

2. **任务不执行**
   - 检查系统时间是否正确
   - 确认任务时间设置是否为UTC时间
   - 查看调度器日志

3. **数据库错误**
   - 检查文件权限
   - 确认磁盘空间充足
   - 备份数据库文件

### 日志查看
```bash
# 查看实时日志
tail -f /var/log/bark-pusher.log

# 或直接运行查看控制台输出
./bark-pusher
```

## 📝 更新日志

### v2.0.0 (Latest)
- ✅ 增加高级推送功能（分组、复制、铃声、图标、链接）
- ✅ 添加自动重试机制
- ✅ 改进Web界面，支持折叠的高级选项
- ✅ 增加环境变量配置支持
- ✅ 优化错误处理和日志记录
- ✅ 改进任务状态显示

### v1.0.0
- ✅ 基础定时推送功能
- ✅ 单/多设备支持
- ✅ Web管理界面
- ✅ SQLite数据存储

## 🤝 贡献指南

1. Fork本项目
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交更改 (`git commit -m 'Add some AmazingFeature'`)
4. 推送分支 (`git push origin feature/AmazingFeature`)
5. 创建Pull Request

## 📄 许可证

本项目采用MIT许可证 - 查看 [LICENSE](LICENSE) 文件了解详情

## 🙏 致谢

- [Bark](https://github.com/Finb/Bark) - 优秀的iOS推送服务
- [Gin](https://github.com/gin-gonic/gin) - 高性能的Go Web框架
- [GORM](https://github.com/go-gorm/gorm) - 优秀的Go ORM库
- [Pico.css](https://picocss.com/) - 简洁的CSS框架

---

**🔔 让定时推送变得简单而强大！**