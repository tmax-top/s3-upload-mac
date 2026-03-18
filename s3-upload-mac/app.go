package main

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"s3-upload-mac/internal/s3service"
	"strings"

	"github.com/wailsapp/wails/v2/pkg/runtime"
)

// App struct
type App struct {
	ctx       context.Context
	s3Service *s3service.S3Service
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		s3Service: s3service.NewS3Service(),
	}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// TestConnection 测试 S3 连接
func (a *App) TestConnection(config s3service.AccountConfig) error {
	return a.s3Service.TestConnection(config)
}

// ListBuckets 列出所有 Bucket
func (a *App) ListBuckets(config s3service.AccountConfig) ([]s3service.BucketInfo, error) {
	return a.s3Service.ListBuckets(config)
}

// ListObjects 列出对象
func (a *App) ListObjects(config s3service.AccountConfig, bucket, prefix, continuationToken string, maxKeys int) (*s3service.ListObjectsResponse, error) {
	if maxKeys <= 0 {
		maxKeys = 100
	}
	return a.s3Service.ListObjects(config, bucket, prefix, continuationToken, maxKeys)
}

// ListAllObjects 递归列出所有对象（用于删除文件夹）
func (a *App) ListAllObjects(config s3service.AccountConfig, bucket, prefix, continuationToken string, maxKeys int) (*s3service.ListObjectsResponse, error) {
	if maxKeys <= 0 {
		maxKeys = 1000
	}
	return a.s3Service.ListAllObjects(config, bucket, prefix, continuationToken, maxKeys)
}

// GetPresignedURL 获取预签名 URL
func (a *App) GetPresignedURL(config s3service.AccountConfig, bucket, key string, expireMinutes int) (string, error) {
	if expireMinutes <= 0 {
		expireMinutes = 60
	}
	return a.s3Service.GetPresignedURL(config, bucket, key, expireMinutes)
}

// HeadObject 获取对象元信息
func (a *App) HeadObject(config s3service.AccountConfig, bucket, key string) (*s3service.HeadObjectResult, error) {
	return a.s3Service.HeadObject(config, bucket, key)
}

// DeleteObject 删除单个对象
func (a *App) DeleteObject(config s3service.AccountConfig, bucket, key string) error {
	return a.s3Service.DeleteObject(config, bucket, key)
}

// DeleteObjects 批量删除对象
func (a *App) DeleteObjects(config s3service.AccountConfig, bucket string, keys []string) error {
	return a.s3Service.DeleteObjects(config, bucket, keys)
}

// CreateFolder 创建文件夹
func (a *App) CreateFolder(config s3service.AccountConfig, bucket, prefix string) error {
	return a.s3Service.CreateFolder(config, bucket, prefix)
}

// UploadFileRequest 上传文件请求
type UploadFileRequest struct {
	TaskID    string                  `json:"taskId"`
	LocalPath string                  `json:"localPath"`
	S3Key     string                  `json:"s3Key"`
	Bucket    string                  `json:"bucket"`
	Config    s3service.AccountConfig `json:"config"`
}

// UploadFile 上传单个文件
func (a *App) UploadFile(req UploadFileRequest) error {
	return a.s3Service.UploadFile(req.Config, req.Bucket, req.S3Key, req.LocalPath, func(progress s3service.UploadProgress) {
		progress.TaskID = req.TaskID
		// 通过 Wails 事件发送进度更新
		runtime.EventsEmit(a.ctx, "upload-progress", progress)
	})
}

// SelectFiles 打开文件选择对话框
func (a *App) SelectFiles() ([]string, error) {
	selection, err := runtime.OpenMultipleFilesDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要上传的文件",
	})
	if err != nil {
		return nil, err
	}
	return selection, nil
}

// SelectFolder 打开文件夹选择对话框
func (a *App) SelectFolder() (string, error) {
	selection, err := runtime.OpenDirectoryDialog(a.ctx, runtime.OpenDialogOptions{
		Title: "选择要上传的文件夹",
	})
	if err != nil {
		return "", err
	}
	return selection, nil
}

// FileInfo 文件信息
type FileInfo struct {
	Path         string `json:"path"`
	Name         string `json:"name"`
	Size         int64  `json:"size"`
	IsDir        bool   `json:"isDir"`
	RelativePath string `json:"relativePath"`
}

// GetFolderFiles 获取文件夹下的所有文件
func (a *App) GetFolderFiles(folderPath string) ([]FileInfo, error) {
	var files []FileInfo

	err := filepath.Walk(folderPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// 跳过目录本身，只收集文件
		if info.IsDir() {
			return nil
		}

		// 计算相对路径
		relPath, err := filepath.Rel(folderPath, path)
		if err != nil {
			relPath = info.Name()
		}

		// 转换为 Unix 风格路径（S3 key）
		relPath = strings.ReplaceAll(relPath, string(os.PathSeparator), "/")

		files = append(files, FileInfo{
			Path:         path,
			Name:         info.Name(),
			Size:         info.Size(),
			IsDir:        false,
			RelativePath: relPath,
		})

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("遍历文件夹失败: %w", err)
	}

	return files, nil
}

// DownloadFile 下载文件
func (a *App) DownloadFile(config s3service.AccountConfig, bucket, key string) (string, error) {
	// 打开保存对话框
	savePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		Title:           "保存文件",
		DefaultFilename: filepath.Base(key),
	})
	if err != nil {
		return "", err
	}
	if savePath == "" {
		return "", nil // 用户取消
	}

	// 获取预签名 URL
	url, err := a.s3Service.GetPresignedURL(config, bucket, key, 60)
	if err != nil {
		return "", err
	}

	// 下载文件内容并保存到指定路径
	resp, err := http.Get(url)
	if err != nil {
		return "", fmt.Errorf("下载失败: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("下载失败，状态码: %d", resp.StatusCode)
	}

	// 创建文件
	out, err := os.Create(savePath)
	if err != nil {
		return "", fmt.Errorf("创建文件失败: %w", err)
	}
	defer out.Close()

	// 复制内容
	_, err = io.Copy(out, resp.Body)
	if err != nil {
		return "", fmt.Errorf("保存文件失败: %w", err)
	}

	return savePath, nil
}

// OpenInBrowser 在浏览器中打开 URL
func (a *App) OpenInBrowser(url string) error {
	cmd := exec.Command("open", url)
	return cmd.Run()
}
