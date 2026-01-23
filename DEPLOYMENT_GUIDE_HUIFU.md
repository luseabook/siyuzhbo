# 部署指南：汇付天下多商户功能更新

本指南概述了将“汇付天下多商户”功能更新部署到您的服务器的步骤。

## 1. 准备文件

以下文件已为您准备好，位于项目根目录：
- **后端二进制文件**: `api-server` (已编译为 Linux/AMD64)
- **前端压缩包**: `web-dist.zip` (包含构建后的静态文件)

## 2. 数据库迁移
**您不需要运行手动 SQL 迁移脚本。**

后端代码使用了 GORM 的 `AutoMigrate` 功能。当您部署新的后端代码，并且它接收到创建或列出汇付商户的第一个请求时，它会自动在您的数据库中创建必要的 `huifu_merchant_accounts` 表。

## 3. 后端部署步骤

1.  **备份配置**：确保您已备份服务器上的 `config.yaml`。
2.  **设置加密密钥（推荐）**：检查您的 `config.yaml`。强烈建议添加一个 `encryption_key` 字段（32位字符），以便安全地存储商户私钥。
    ```yaml
    # config.yaml 示例
    security:
      encryption_key: "your-32-char-random-string-here!!"
    ```
    *（如果您不设置此项，系统将使用默认的硬编码密钥，安全性较低。）*
3.  **上传并替换**：
    *   停止运行中的后端服务（例如：`systemctl stop api-server`）。
    *   将根目录下的 `api-server` 文件上传到服务器，替换旧的可执行文件。
    *   确保文件具有执行权限：`chmod +x api-server`
4.  **重启服务**：
    *   启动服务（例如：`systemctl start api-server`）。
    *   检查日志以确保其正常启动。

## 4. 前端部署步骤

1.  **上传文件**：
    *   将根目录下的 `web-dist.zip` 上传到您 Web 服务器的目录。
2.  **解压安装**：
    *   解压 `web-dist.zip` 到您的 Web 服务器根目录（例如 `/var/www/tenant-web/` 或 Nginx 指向的任何位置）。
    *   确保替换了旧的 `assets` 和 `index.html`。
    *   例如：`unzip -o web-dist.zip -d /var/www/tenant-web/`

## 5. 部署后验证

1.  登录管理后台。
2.  进入 **设置 > 支付配置**。
3.  验证是否出现了新的 **"汇付天下（多商户）"** 标签页。
4.  尝试添加一个商户，以确保数据库表自动创建成功。
