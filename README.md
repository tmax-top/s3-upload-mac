# S3 Upload Mac

> 一个用 **Wails + Vue 3** 写的 macOS 桌面 S3 客户端：多账号组管理、目录化浏览、文件夹整体上传、图片预览。
> A native macOS S3 browser & uploader built with Wails (Go) and Vue 3.

专为「**手里只有一个桶级权限的 AK/SK**」这种场景设计 —— 不需要 `s3:ListAllMyBuckets`，
指定 Bucket 之后照样能浏览、上传、删除。

---

## 特性

**账号与浏览**
- 多账号组管理：AK / SK / Region / 自定义端点 / 指定 Bucket / CDN 域名，支持一键测试连接
- Bucket 与对象浏览：目录层级、面包屑导航、Continuation Token 分页懒加载
- **目标前缀跳转**：输入前缀回车（或点「跳转」）直达该前缀
- **当前目录搜索**：关键字过滤 + 命中高亮，自动翻页拉全当前目录，不受首屏 100 条限制

**上传**
- 多文件上传、整个文件夹上传（自动保持目录结构并补上 S3 key path）
- 按扩展名自动设置 `Content-Type`
- 大文件走 `s3manager` 分片上传（5 MB/片，并发 3）
- 实时进度：整体进度 + 单文件进度条 + 上传速度
- 上传队列：暂停/继续、重试失败项、清空；上传完成后自动刷新列表

**其他操作**
- 新建文件夹（PutObject 一个 `prefix/` 占位对象）
- 删除：单文件；文件夹则递归列出全部对象后批量删除
- 下载：通过预签名 URL（60 分钟有效）
- 预览面板：类型 / 大小 / 修改时间 / `Content-Type` / ETag / Key / HTTP 访问地址
- 图片支持右侧缩略图 + 点击全屏预览
- 复制 S3 Key、复制访问地址（配置了 CDN 域名则优先生成 CDN 直链）
- 底部内置调试面板，可查看所有 S3 请求日志，便于排查

---

## 技术栈

| 层 | 选型 |
|---|---|
| 桌面壳 | Wails v2.11 |
| 后端 | Go 1.22 + aws-sdk-go v1.55 |
| 前端 | Vue 3 + TypeScript + Vite |
| UI | Naive UI 2.43 + `@vicons/ionicons5` |
| 状态 | Pinia |
| 持久化 | 账号配置存本地 `localStorage` |

---

## 快速开始

### 方式一：下载安装

从 [Releases](https://github.com/tmax-top/s3-upload-mac/releases) 下载
`S3-Upload-Mac-macos-universal.dmg`（同时支持 Apple Silicon 与 Intel），拖进「应用程序」即可。

> ⚠️ 当前为 **ad-hoc 签名**（没有 Apple Developer ID 证书）。若首次打开被 Gatekeeper 拦下，
> 请右键 → 打开；或执行：
> ```bash
> xattr -dr com.apple.quarantine /Applications/s3-upload-mac.app
> ```

### 方式二：从源码构建

**前置依赖**

- Go 1.22+
- Node.js 18+
- [Wails CLI v2](https://wails.io/docs/gettingstarted/installation)：`go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- macOS 需要 Xcode Command Line Tools：`xcode-select --install`

```bash
git clone git@github.com:tmax-top/s3-upload-mac.git
cd s3-upload-mac

# 安装前端依赖（wails build 也会自动执行，这里只是让 IDE 不报错）
cd frontend && npm install && cd ..

# 开发模式（热重载，改前端会即时生效）
wails dev

# 生产构建
wails build -skipbindings
```

**为什么带 `-skipbindings`？** Wails CLI 重新生成 `frontend/wailsjs/` bindings 时对 Go 工具链版本比较敏感，
本仓库选择把 bindings 一并提交、构建时跳过重新生成。因此**改动 Go 侧对外方法签名（`app.go`）后，
需要手动同步 `frontend/wailsjs/go/main/App.d.ts`**。

产出：`build/bin/s3-upload-mac.app`。需要 universal 二进制或多架构打包：

```bash
wails build -skipbindings -platform darwin/universal -clean
```

---

## 账号配置与 IAM 权限

### 需要的权限

| 操作 | 所需权限 | 级别 |
|---|---|---|
| 浏览对象、文件夹递归删除前枚举 | `s3:ListBucket` | 桶级 |
| 图片预览、下载 | `s3:GetObject` | 桶级 |
| 上传、新建文件夹 | `s3:PutObject` | 桶级 |
| 删除文件 / 文件夹 | `s3:DeleteObject` | 桶级 |
| 列出账号下所有 Bucket | `s3:ListAllMyBuckets` | **账号级（非必需）** |

### 「指定 Bucket」是必填项

因为很多实际使用的 AK 只被授予了**某一个桶**的权限，`ListBuckets`（`GET /`，账号级接口）必然返回 `AccessDenied`。
所以账号组里的**「指定 Bucket」为必填**：所有浏览、上传、删除都限定在该桶内，「测试连接」也会自动改用
桶级探测（`ListObjects` + `MaxKeys=1`），不再要求 `s3:ListAllMyBuckets`。

推荐的最小策略（把 `<bucket>` 换成你的桶名）：

```json
{
  "Version": "2012-10-17",
  "Statement": [
    {
      "Effect": "Allow",
      "Action": ["s3:ListBucket"],
      "Resource": "arn:aws:s3:::<bucket>"
    },
    {
      "Effect": "Allow",
      "Action": ["s3:PutObject", "s3:GetObject", "s3:DeleteObject"],
      "Resource": "arn:aws:s3:::<bucket>/*"
    }
  ]
}
```

> 注意 `s3:ListBucket` 作用在**桶本身**上，`s3:PutObject` 等作用在 `桶/*` 上 —— 这两个 ARN 写法不一样，
> 写错是最常见的 `AccessDenied` 来源。

### 上传后文件能公开访问吗？

默认**不能**。S3 对象默认私有，应用内预览走的是临时预签名 URL。要让文件可公开读取，选其一：

1. 配置 Bucket Policy 允许公开读
2. CloudFront / CDN 回源 S3，并在账号组里填「CDN 域名」，应用会用它生成直链
3. 对象 ACL 设为 `public-read`（需桶未开启 Block Public Access）

---

## 项目结构

```
.
├── main.go                      # Wails 入口，窗口配置 + go:embed frontend/dist
├── app.go                       # 暴露给前端的绑定方法（ListObjects / UploadFile / ...）
├── internal/s3service/service.go # S3 核心逻辑：session 缓存、分页列出、上传、预签名、探测
├── cmd/devserver/main.go        # 纯前端调试用的 HTTP 服务（:8080），复用同一个 s3service
├── frontend/src/
│   ├── components/              # Sidebar / MainContent / PreviewPanel / UploadQueue / DebugPanel / AccountModal
│   ├── composables/api.ts       # API 适配层：Wails 环境走 binding，浏览器环境走 HTTP
│   ├── composables/uploadExecutor.ts  # 上传队列执行器（并发调度、进度事件）
│   ├── stores/                  # Pinia：account / s3 / upload / settings
│   └── types/index.ts
├── build/darwin/Info.plist      # macOS 应用元信息
└── wails.json
```

---

## 开发技巧

### 只调前端，不起 Wails

`api.ts` 会检测 `window.go` 是否存在：不存在就自动切到 HTTP 模式，请求 `http://localhost:8080/api/*`。
于是可以完全脱离 Wails 迭代 UI：

```bash
# 终端 1：真实 S3 的 HTTP 代理
go run ./cmd/devserver

# 终端 2：前端热重载（默认 http://localhost:5173）
cd frontend && npm run dev
```

### 单独渲染某个组件做视觉核对

改布局类代码时，可以临时建一个入口单独挂载组件（例如只挂 `AccountModal`），
再用无头 Chrome 截图核对，不必启动整个应用：

```bash
"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome" --headless=new \
  --no-first-run --user-data-dir=/tmp/chrome-check \
  --window-size=560,680 --virtual-time-budget=6000 \
  --screenshot=/tmp/check.png http://localhost:5173/__check.html
```

> Chrome 截完图不一定自己退出（可能卡在自更新），拿到图片后手动结束进程即可。
> 记得核对完**删掉临时入口文件**，否则会被打进 `frontend/dist`。

### 打包分发

```bash
# DMG：staging 目录放 .app + /Applications 软链
hdiutil create -volname "S3 Upload Mac" -srcfolder <stage> -ov -format UDZO out.dmg

# ZIP：必须用 ditto，zip -r 会丢签名与扩展属性
ditto -c -k --sequesterRsrc --keepParent s3-upload-mac.app out.zip
```

---

## 已知限制

- **没有拖拽上传**，只能通过「上传」按钮选择文件/文件夹
- 对象表格不支持点表头排序，也不支持多选批量操作（删除是逐行或整个文件夹递归）
- 分片上传由 `s3manager` 托管，**不支持断点续传**（应用退出后需重传）
- 未做应用内更新检查，升级需重新下载
- 仅 ad-hoc 签名，面向团队外分发需要自备 Apple Developer ID 并做公证

---

## 安全说明

- AK/SK 仅保存在本机 `localStorage`，不经过任何第三方服务器，应用也不含遥测/统计
- 预览与下载使用**临时**预签名 URL，不修改对象的 ACL
- 建议为每个用途单独申请最小权限的 AK，不要复用管理员密钥
- 发现安全问题请开 Issue，不要直接贴出你的 AK/SK

---

## License

[MIT](LICENSE)

## 致谢

[Wails](https://wails.io/) · [Naive UI](https://www.naiveui.com/) · [AWS SDK for Go](https://github.com/aws/aws-sdk-go) · [ionicons5](https://github.com/antfu/unplugin-icons)
