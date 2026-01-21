# 阿里云CDN配置指南

本文档描述私域直播带货SaaS系统的CDN配置方案，满足Requirements 11.1, 11.2, 11.3, 11.5的要求。

## 1. CDN域名配置

### 1.1 域名规划

| 域名 | 用途 | 源站 |
|------|------|------|
| cdn.example.com | 前端静态资源 | OSS Bucket |
| static.example.com | 上传文件 | OSS Bucket |
| api.example.com | API服务 | SLB/K8s Ingress |

### 1.2 添加CDN域名

1. 登录阿里云CDN控制台
2. 点击"域名管理" -> "添加域名"
3. 填写加速域名和源站信息
4. 选择业务类型：图片小文件/大文件下载/视音频点播

## 2. 缓存配置

### 2.1 前端静态资源缓存 (Requirements 11.1)

**配置路径**: 域名管理 -> 缓存配置 -> 缓存过期时间

```
# 前端资源 - 1年TTL
路径: /assets/*
缓存时间: 31536000秒 (1年)
权重: 99

# JS/CSS文件 - 1年TTL (带hash)
路径: *.js, *.css
缓存时间: 31536000秒 (1年)
权重: 98

# 图片资源 - 1年TTL
路径: *.jpg, *.jpeg, *.png, *.gif, *.webp, *.ico, *.svg
缓存时间: 31536000秒 (1年)
权重: 97

# 字体文件 - 1年TTL
路径: *.woff, *.woff2, *.ttf, *.eot
缓存时间: 31536000秒 (1年)
权重: 96
```

### 2.2 API响应不缓存 (Requirements 11.2)

```
# API接口 - 不缓存
路径: /api/*
缓存时间: 0秒
权重: 100

# 健康检查 - 不缓存
路径: /health, /ready
缓存时间: 0秒
权重: 100
```

### 2.3 上传文件缓存 (Requirements 11.3)

```
# 用户上传图片 - 1天TTL
路径: /uploads/images/*
缓存时间: 86400秒 (1天)
权重: 95

# 用户上传视频 - 1天TTL
路径: /uploads/videos/*
缓存时间: 86400秒 (1天)
权重: 95

# 直播回放 - 7天TTL
路径: /playback/*
缓存时间: 604800秒 (7天)
权重: 94
```

## 3. HTTPS配置 (Requirements 11.5)

### 3.1 SSL证书配置

1. 在CDN控制台选择"HTTPS配置"
2. 上传SSL证书或选择已有证书
3. 开启HTTPS安全加速

### 3.2 TLS版本配置

```yaml
# 强制TLS 1.2+
最低TLS版本: TLSv1.2
支持版本: TLSv1.2, TLSv1.3

# 加密套件配置
优先使用: ECDHE-RSA-AES256-GCM-SHA384
         ECDHE-RSA-AES128-GCM-SHA256
         ECDHE-RSA-AES256-SHA384
```

### 3.3 HTTP到HTTPS跳转

```
# 强制HTTPS
HTTP -> HTTPS 跳转: 开启
跳转类型: 301永久重定向
```

## 4. 性能优化配置

### 4.1 智能压缩

```yaml
# 开启Gzip压缩
压缩类型: Gzip
压缩文件类型:
  - text/html
  - text/css
  - text/javascript
  - application/javascript
  - application/json
  - application/xml
  - image/svg+xml
```

### 4.2 HTTP/2配置

```yaml
# 开启HTTP/2
HTTP/2: 开启
Server Push: 可选开启
```

### 4.3 Range回源

```yaml
# 大文件分片回源
Range回源: 开启
适用场景: 视频文件、大图片
```

## 5. 安全配置

### 5.1 防盗链配置

```yaml
# Referer防盗链
类型: 白名单
允许空Referer: 否
白名单:
  - *.example.com
  - localhost
```

### 5.2 IP黑白名单

```yaml
# 根据需要配置
类型: 黑名单
IP列表: 根据实际情况添加
```

### 5.3 URL鉴权

```yaml
# 私有内容鉴权
鉴权类型: A类型
主KEY: [配置密钥]
备KEY: [配置备用密钥]
有效时间: 3600秒
```

## 6. 缓存刷新配置

### 6.1 自动刷新

```yaml
# 版本更新时刷新
触发条件: 前端部署完成
刷新类型: 目录刷新
刷新路径: /assets/
```

### 6.2 API刷新接口

```go
// 调用阿里云CDN刷新API
func RefreshCDNCache(paths []string) error {
    // 使用阿里云SDK调用RefreshObjectCaches接口
    // 刷新时间: 5分钟内生效 (Requirements 11.4)
}
```

## 7. 监控告警

### 7.1 监控指标

- 带宽使用量
- 请求数
- 命中率
- 回源带宽
- 4xx/5xx错误率

### 7.2 告警规则

```yaml
# 命中率告警
指标: 命中率
阈值: < 90%
持续时间: 5分钟
级别: Warning

# 错误率告警
指标: 5xx错误率
阈值: > 1%
持续时间: 5分钟
级别: Critical
```

## 8. 成本优化

### 8.1 流量包配置

- 根据预估流量购买流量包
- 选择合适的计费方式（按流量/按带宽峰值）

### 8.2 区域配置

```yaml
# 加速区域
中国大陆: 开启
港澳台及海外: 根据业务需求
```

## 9. 配置检查清单

- [ ] SSL证书已配置且有效
- [ ] TLS 1.2+已强制
- [ ] 前端资源缓存1年
- [ ] API响应不缓存
- [ ] 上传文件缓存1天
- [ ] Gzip压缩已开启
- [ ] HTTP/2已开启
- [ ] 防盗链已配置
- [ ] 监控告警已配置
