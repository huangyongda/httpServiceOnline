# Image HTTP Service

这是一个轻量的图片/视频静态浏览与缩略图服务，使用 Go 编写，适合把媒体文件放在目录中并通过浏览器进行按日期分组浏览与播放。

**主要功能**
- 浏览图片（jpg/jpeg/png/gif）和视频（mp4/mov/avi/mkv）
- 自动生成并缓存 100x100 中心裁剪缩略图（保存在 `thumb/`）
- 视频自动提取第一帧作为缩略图（通过 `ffmpeg`）并显示时长（通过 `ffprobe`）
- 按文件名中的 YYYYMMDD 或文件修改时间进行日期分组
- 提供简单的 API：`/dirname` 查询目录，`/thumbImg/` 获取缩略图，静态文件由根路径提供

**注意**：程序在启动时会检查 `ffmpeg` 是否存在；若缺失会打印提示并退出。

**仓库布局（简要）**

```
imghttpservice/
├── main.go                 # 服务实现（路由、缩略图、日期提取等）
├── index.html              # 前端页面（内嵌到二进制）
├── static/                 # 媒体文件根目录（可通过 config.yaml 修改）
└── thumb/                  # 自动生成的缩略图缓存
```

快速开始

1) 安装依赖工具（必须）：

```bash
# macOS
brew install ffmpeg

# Ubuntu/Debian
sudo apt-get install ffmpeg
```

2) 使用源码运行：

```bash
go mod download
go run main.go
```

3) 或运行已编译的二进制（仓库里包含平台二进制）：

```bash
./httpservice-macos-amd64    # 或 httpservice-linux-amd64 / httpservice-macos-arm64
```

4) 打开浏览器访问： `http://localhost:8080`

配置

程序会尝试读取当前目录下的 `config.yaml`（可选），支持字段：

- `static`：静态文件根目录（默认 `./static`）
- `port`：服务端口（默认 `8080`）

示例 `config.yaml`：

```yaml
static: ./static
port: 8080
```

路由与接口

- `GET /` ：返回内嵌的 `index.html`（前端 UI）。静态媒体文件由静态目录直接提供。
- `GET /dirname?path=<dir>` ：返回目录下的文件列表（JSON），每项包含 `type`（image|video|dir）、`date`、`thumb`（缩略图路径，可直接访问）、`full`（文件或目录路径）、视频时含 `duration`。
- `GET /thumbImg/<relpath>` ：返回（并在必要时生成）缩略图；对于视频缩略图路径通常以 `.mp4.jpg` 等形式请求。

缩略图规则

- 缩略图保存在仓库的 `thumb/` 下，对应源文件的相对路径。
- 图片：`/thumbImg/<relpath>` 对应 `thumb/<relpath>`。
- 视频：前端请求 `/thumbImg/<relpath>.jpg`，服务会通过 `ffmpeg` 提取第一帧并生成对应的 jpg 缩略图。

如何组织媒体文件

将媒体文件放到 `static/`（或通过 `config.yaml` 指定的目录）下，支持按日期建立子目录，也支持扁平文件名中包含 YYYYMMDD 来提取日期分组。

示例：

```
static/
├── 2026-01/
│   ├── photo1.jpg
│   └── video1.mp4
└── vacation.jpg   # 若文件名不含日期，则使用修改时间
```

实现细节（快速参考）

- 日期提取函数：`extractDateFromName`，会匹配文件名中的连续 8 位数字并尝试解析为 `YYYYMMDD`。
- 缩略图生成：`generateThumb(src,dst)`，按最短边缩放到 100px，再中心裁剪为 100x100。
- 视频时长：通过 `ffprobe` 获取并转换为 `MM:SS`。

建议与常见问题

- 若服务提示找不到 `ffmpeg`，请先安装系统的 ffmpeg。运行 `ffmpeg -version` 验证。
- 若要改变缩略图大小或质量，可修改 `main.go` 中 `generateThumb` 的相关常量与 `jpeg.Encode` 的质量参数。

引用文件

- 服务实现：[main.go](main.go)
- 前端页面：[index.html](index.html)
- 可选配置：[config.yaml](config.yaml)



### 效果

![alt text](image.png)
![alt text](image-1.png)

许可证

MIT