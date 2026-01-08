# Image HTTP Service

一个功能强大的图片和视频浏览服务，支持缩略图生成、目录导航和媒体文件管理。

## 功能特性

- 📸 **图片浏览**：支持 JPG、JPEG、PNG、GIF 格式的图片展示
- 🎬 **视频支持**：支持 MP4、MOV、AVI、MKV 格式的视频，自动生成第一帧作为缩略图和显示时长
- 🗂️ **目录导航**：可视化目录浏览，轻松查看文件夹结构
- 🖼️ **智能缩略图**：自动生成 100x100 的缩略图，支持中心裁剪和比例缩放
- 📅 **日期分组**：根据文件名或修改时间自动提取日期，按日期分组展示媒体文件
- 🚀 **懒加载**：实现图片的懒加载，提高加载性能
- 🌐 **响应式设计**：网格布局自适应，适配各种屏幕尺寸
- 🎞️ **视频元数据**：使用 ffprobe 提取视频时长信息

## 环境要求

- Go 1.11 或以上
- FFmpeg（用于视频处理）
  ```bash
  # macOS
  brew install ffmpeg
  
  # Ubuntu/Debian
  sudo apt-get install ffmpeg
  
  # CentOS/RHEL
  sudo yum install ffmpeg
  ```

## 项目结构

```
imghttpservice/
├── main.go              # 后端服务代码
├── static/              # 前端文件和媒体文件
│   ├── index.html       # 前端页面
│   └── [日期文件夹]/     # 按日期组织的媒体文件
├── thumb/               # 自动生成的缩略图缓存目录
└── README.md            # 项目文档
```

## 安装和运行

### 1. 克隆项目
```bash
git clone https://github.com/huangyongda/httpServiceOnline.git
cd httpServiceOnline
```

### 2. 安装依赖
```bash
go mod download
```

### 3. 运行服务
```bash
go run main.go
```

服务将在 `http://localhost:8080` 启动

### 4. 访问服务
在浏览器中打开 `http://localhost:8080`

## 使用说明

### 文件组织

在 `static` 文件夹中组织媒体文件。程序会自动：
1. 从文件名中提取 YYYYMMDD 格式的日期
2. 若找不到有效日期，使用文件的修改时间
3. 按日期分组展示

**文件名示例：**
- `20260105_photo.jpg` → 显示在 2026-01-05
- `IMG_20260108.mp4` → 显示在 2026-01-08
- `vacation.jpg` → 显示在修改时间对应的日期

### 目录结构

在 `static` 中创建子目录，服务会在导航栏显示文件夹图标。点击可进入查看该目录下的媒体文件。

```
static/
├── 2026-01/
│   ├── photo1.jpg
│   └── video1.mp4
└── 2025-12/
    └── family.jpg
```

## API 接口

### GET /dirname
获取指定目录的文件列表

**参数：**
- `path`：目录路径（可选，默认为 `/`）

**响应格式：**
```json
[
  {
    "type": "image",
    "date": "2026-01-08",
    "thumb": "/thumbImg/2026-01/photo.jpg",
    "full": "/2026-01/photo.jpg"
  },
  {
    "type": "video",
    "date": "2026-01-08",
    "thumb": "/thumbImg/2026-01/video.mp4.jpg",
    "full": "/2026-01/video.mp4",
    "duration": "02:30"
  },
  {
    "type": "dir",
    "date": "2026-01-08",
    "full": "/2026-01"
  }
]
```

### 效果

![alt text](image.png)
![alt text](image-1.png)



### GET /thumbImg/:path
获取缩略图（自动生成并缓存）

## 前端特性

- **网格布局**：支持自适应列数的图片和视频网格
- **模态框预览**：点击缩略图查看大图
- **视频播放**：点击视频缩略图在新标签页打开播放
- **日期分组**：媒体文件按日期分组展示
- **文件夹导航**：可视化文件夹浏览，黄色文件夹图标标识

## 技术栈

### 后端
- Go 标准库
- `image` 包：图片处理
- `nfnt/resize`：图片缩放
- FFmpeg/FFprobe：视频处理

### 前端
- HTML5
- CSS3（网格布局、Flexbox）
- Vanilla JavaScript
- IntersectionObserver API（懒加载）

## 常见问题

### Q: 如何改变缩略图大小？
A: 在 `main.go` 中修改 `generateThumb` 函数的 `100` 值

### Q: 如何支持更多的视频格式？
A: 修改 `isVideo` 函数，添加更多的文件扩展名

### Q: 视频时长显示错误怎么办？
A: 确保系统已安装 ffmpeg，运行 `ffmpeg -version` 检查

### Q: 缩略图生成很慢怎么办？
A: 修改 `jpeg.Encode` 的质量参数（第二个参数），质量越低生成越快

## 许可证

MIT License