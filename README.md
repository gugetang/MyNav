# MyNav

自托管网站导航面板。

MyNav is a self-hosted website navigation panel.

## 功能

- 分组 + 网站卡片，清晰整理常用站点
- 拖拽排序分组和卡片
- 无需登录即可公开浏览，登录后可编辑
- 站内搜索
- 两种图标样式：方形圆角、长方形圆角（可切换）
- 浅色 / 深色 / 跟随系统主题
- 备份导出与导入

## 部署（docker-compose）

### 环境要求

- Docker 和 docker compose（v2）
- 服务器 5555 端口未被占用

### 部署步骤

```bash
git clone https://github.com/gugetang/MyNav.git
cd MyNav
docker compose up -d --build
```

打开 http://服务器IP:5555，首次运行按页面提示创建管理员账号即可使用。

### 说明

- 服务监听 5555 端口（`docker-compose.yml` 里映射 `5555:5555`，容器内 `MYNAV_PORT=5555`）。
- 数据通过命名卷 `mynav-data` 持久化到 `/data`，容器删除重建也不会丢。
- 容器 `restart: unless-stopped`，服务器重启后自动启动。

### 常用操作

```bash
# 查看日志
docker compose logs -f

# 停止
docker compose down

# 重启
docker compose restart
```

## 配置

| 环境变量 | 默认值 | 说明 |
| --- | --- | --- |
| `MYNAV_PORT` | `5555` | 服务监听端口 |
| `MYNAV_DATA_DIR` | `/data`（Docker 内） | 数据目录，数据库文件位于 `<数据目录>/mynav.db` |

修改端口时，同步修改 `docker-compose.yml` 中的端口映射和 `MYNAV_PORT`。

## 升级

拉取最新代码后重新构建启动即可：

```bash
git pull
docker compose up -d --build
```

数据保存在卷 `mynav-data` 中，升级不会丢失。

## 许可证

MIT License
