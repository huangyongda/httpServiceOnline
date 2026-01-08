package main

import (
	"encoding/json"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/nfnt/resize"
)

var thumbMutex sync.Mutex

func main() {

	//检查是否安装 ffmpeg
	_, err := exec.LookPath("ffmpeg")
	if err != nil {
		fmt.Println("请先安装 ffmpeg 工具")
		return
	}

	preGenerateThumbs()
	http.HandleFunc("/thumbImg/", thumbHandler)
	http.Handle("/", http.FileServer(http.Dir("./static")))
	http.HandleFunc("/dirname", dirHandler) // 新路由
	http.ListenAndServe(":8080", nil)
}

func dirHandler(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Query().Get("path")
	dir := filepath.Join("static", filepath.Clean(path))

	files, err := os.ReadDir(dir)
	if err != nil {
		http.Error(w, "目录不存在", 404)
		return
	}

	var list []map[string]string
	for _, f := range files {
		info, _ := f.Info()
		if isHtml(f.Name()) {
			continue
		}
		modTime := info.ModTime().Format("2006-01-02")
		extractDateFromNameResult, err := extractDateFromName(f.Name())
		if err == nil {
			modTime = extractDateFromNameResult
		}

		item := map[string]string{
			"date": modTime,
			"type": "file",
		}
		if isDir(filepath.Join(dir, f.Name())) {
			item["type"] = "dir"
			relPath := filepath.Join(path, f.Name())
			if strings.HasPrefix(relPath, "/") == false {
				relPath = "/" + relPath
			}
			item["full"] = relPath

		}
		if isVideo(f.Name()) {
			relPath := filepath.Join(path, f.Name())
			if strings.HasPrefix(relPath, "/") == false {
				relPath = "/" + relPath
			}
			duration, err := getVideoDurationMMSS(filepath.Join("static", relPath))
			if err != nil {
				duration = "00:00"
			}
			item["thumb"] = "/thumbImg" + relPath + ".jpg" // 假设视频缩略图为 jpg
			item["full"] = relPath
			item["type"] = "video"
			item["duration"] = duration
		}

		if isImage(f.Name()) {
			relPath := filepath.Join(path, f.Name())
			if strings.HasPrefix(relPath, "/") == false {
				relPath = "/" + relPath
			}
			item["thumb"] = "/thumbImg" + relPath
			item["full"] = relPath
			item["type"] = "image"
		}
		list = append(list, item)
	}

	json.NewEncoder(w).Encode(list)
}

// getVideoDurationMMSS 获取视频时长，返回 "MM:SS" 格式的字符串，例如 "10:12"
func getVideoDurationMMSS(videoPath string) (string, error) {
	// 调用 ffprobe 获取视频元数据（JSON 格式）
	cmd := exec.Command("ffprobe",
		"-v", "quiet",
		"-show_format",
		"-of", "json",
		videoPath,
	)

	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("ffprobe failed: %w", err)
	}

	// 解析 JSON
	var result struct {
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal(output, &result); err != nil {
		return "", fmt.Errorf("failed to parse ffprobe output: %w", err)
	}

	// 转换为秒（浮点数）
	durationSec, err := strconv.ParseFloat(result.Format.Duration, 64)
	if err != nil {
		return "", fmt.Errorf("invalid duration value: %w", err)
	}

	// 转换为 MM:SS（总分钟数可能 > 59）
	duration := time.Duration(durationSec * float64(time.Second))
	totalSeconds := int64(duration.Seconds())
	minutes := totalSeconds / 60
	seconds := totalSeconds % 60

	return fmt.Sprintf("%02d:%02d", minutes, seconds), nil
}

// extractDateFromName 从任意文件名中提取第一个有效的 YYYYMMDD 日期并格式化为 YYYY-MM-DD
func extractDateFromName(filename string) (string, error) {
	// 匹配所有连续8位数字（可能为日期）
	re := regexp.MustCompile(`\d{8}`)
	matches := re.FindAllString(filename, -1)

	for _, match := range matches {
		// 尝试解析为日期
		if t, err := time.Parse("20060102", match); err == nil {
			// 额外：可选验证是否为合理日期（time.Parse 已做基础校验，如 2月30日会失败）
			// 例如：拒绝年份小于1900或大于2100的（按需调整）
			year := t.Year()
			if year >= 1900 && year <= 2100 {
				return t.Format("2006-01-02"), nil
			}
		}
		// 如果解析失败，继续尝试下一个匹配
	}

	return "", fmt.Errorf("no valid YYYYMMDD date found in '%s'", filename)
}

func thumbHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/thumbImg/")
	filePath := filepath.Join("static", path)

	// 只处理图片
	if !isImage(filePath) {
		http.NotFound(w, r)
		return
	}

	thumbPath := filepath.Join("thumb", path)

	thumbMutex.Lock()
	if _, err := os.Stat(thumbPath); os.IsNotExist(err) {
		// 如果路径是.mp4.jpg 或 .mov.jpg 或 .avi.jpg 或 .mkv.jpg，先生成视频第一帧缩略图
		if strings.HasSuffix(filePath, ".mp4.jpg") || strings.HasSuffix(filePath, ".mov.jpg") || strings.HasSuffix(filePath, ".avi.jpg") || strings.HasSuffix(filePath, ".mkv.jpg") {
			// 去掉.jpg后缀，得到视频文件路径
			filePath = strings.TrimSuffix(filePath, ".jpg")
			// 生成视频第一帧图片临时路径
			thumbPathTmp := strings.TrimSuffix(thumbPath, ".jpg") + "_firstframe.jpg"
			if err := getVideoFirstFrames(filePath, thumbPathTmp); err != nil {
				thumbMutex.Unlock()
				http.Error(w, "生成视频缩略图失败", 500)
				return
			}
			defer os.Remove(thumbPathTmp) // 使用后删除临时文件
			filePath = thumbPathTmp       // 使用生成的第一帧图片作为源
		}
		if err := generateThumb(filePath, thumbPath); err != nil {
			thumbMutex.Unlock()
			http.Error(w, "生成缩略图失败", 500)
			return
		}
	}

	thumbMutex.Unlock()

	http.ServeFile(w, r, thumbPath)
}

func isImage(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".jpg" || ext == ".jpeg" || ext == ".png" || ext == ".gif"
}

func isHtml(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".html"
}
func isDir(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}
	return info.IsDir()
}
func isVideo(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".mp4" || ext == ".mov" || ext == ".avi" || ext == ".mkv"
}

func getVideoFirstFrames(src string, dst string) (err error) {
	// 使用 ffmpeg 提取第一帧作为缩略图
	err = os.MkdirAll(filepath.Dir(dst), 0755)
	if err != nil {
		return err
	}
	cmd := fmt.Sprintf("ffmpeg -i \"%s\" -ss 00:00:01.000 -vframes 1 \"%s\"", src, dst)
	exec.Command("sh", "-c", cmd).Run()
	return nil
}

// 修改 generateThumb 函数
func generateThumb(src, dst string) error {

	os.MkdirAll(filepath.Dir(dst), 0755)

	file, err := os.Open(src)
	if err != nil {
		return err
	}
	defer file.Close()

	img, _, err := image.Decode(file)
	if err != nil {
		return err
	}

	b := img.Bounds()
	width := b.Dx()
	height := b.Dy()

	// 最短边缩放到100像素，等比缩放
	var newWidth, newHeight int
	if width < height {
		newWidth = 100
		newHeight = height * 100 / width
	} else {
		newHeight = 100
		newWidth = width * 100 / height
	}

	resized := resize.Resize(uint(newWidth), uint(newHeight), img, resize.Lanczos3)

	// 中心裁剪为 100x100
	offsetX := (newWidth - 100) / 2
	offsetY := (newHeight - 100) / 2
	// 替换中心裁剪部分
	cropRect := image.Rect(offsetX, offsetY, offsetX+100, offsetY+100)
	cropped := image.NewRGBA(image.Rect(0, 0, 100, 100))
	draw.Draw(cropped, cropped.Bounds(), resized, cropRect.Min, draw.Src)
	out, err := os.Create(dst)
	if err != nil {
		return err
	}
	defer out.Close()

	if strings.HasSuffix(strings.ToLower(dst), ".png") {
		return png.Encode(out, cropped)
	}

	// JPEG 需要白色背景（若有透明）
	rgba := image.NewRGBA(cropped.Bounds())
	draw.Draw(rgba, rgba.Bounds(), image.White, image.Point{}, draw.Src)
	draw.Draw(rgba, rgba.Bounds(), cropped, cropped.Bounds().Min, draw.Over)

	return jpeg.Encode(out, rgba, &jpeg.Options{Quality: 90})
}

// 预生成所有图片缩略图（可选，启动时运行）
func preGenerateThumbs() error {
	return filepath.WalkDir("static", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !isImage(path) {
			return err
		}
		thumbPath := filepath.Join("thumb", strings.TrimPrefix(path, "static"+string(filepath.Separator)))
		if _, err := os.Stat(thumbPath); os.IsNotExist(err) {
			generateThumb(path, thumbPath)
		}
		return nil
	})
}
