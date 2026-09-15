package s3service

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/aws/aws-sdk-go/aws"
	"github.com/aws/aws-sdk-go/aws/awserr"
	"github.com/aws/aws-sdk-go/aws/credentials"
	"github.com/aws/aws-sdk-go/aws/session"
	"github.com/aws/aws-sdk-go/service/s3"
	"github.com/aws/aws-sdk-go/service/s3/s3manager"
)

// ContentTypeMap 文件扩展名到 Content-Type 的映射
var ContentTypeMap = map[string]string{
	// 图片
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
	".png":  "image/png",
	".gif":  "image/gif",
	".webp": "image/webp",
	".svg":  "image/svg+xml",
	".bmp":  "image/bmp",
	".ico":  "image/x-icon",
	".tiff": "image/tiff",
	".tif":  "image/tiff",
	".heic": "image/heic",
	".avif": "image/avif",

	// 视频
	".mp4":  "video/mp4",
	".webm": "video/webm",
	".avi":  "video/x-msvideo",
	".mov":  "video/quicktime",
	".wmv":  "video/x-ms-wmv",
	".flv":  "video/x-flv",
	".mkv":  "video/x-matroska",
	".m3u8": "application/x-mpegURL",
	".ts":   "video/MP2T",

	// 音频
	".mp3":  "audio/mpeg",
	".wav":  "audio/wav",
	".flac": "audio/flac",
	".ogg":  "audio/ogg",
	".aac":  "audio/aac",
	".wma":  "audio/x-ms-wma",
	".m4a":  "audio/mp4",

	// 文档
	".pdf":  "application/pdf",
	".doc":  "application/msword",
	".docx": "application/vnd.openxmlformats-officedocument.wordprocessingml.document",
	".xls":  "application/vnd.ms-excel",
	".xlsx": "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet",
	".ppt":  "application/vnd.ms-powerpoint",
	".pptx": "application/vnd.openxmlformats-officedocument.presentationml.presentation",
	".txt":  "text/plain",
	".csv":  "text/csv",
	".rtf":  "application/rtf",
	".odt":  "application/vnd.oasis.opendocument.text",
	".ods":  "application/vnd.oasis.opendocument.spreadsheet",
	".odp":  "application/vnd.oasis.opendocument.presentation",

	// 代码
	".html":  "text/html",
	".htm":   "text/html",
	".css":   "text/css",
	".js":    "application/javascript",
	".json":  "application/json",
	".xml":   "application/xml",
	".yaml":  "application/x-yaml",
	".yml":   "application/x-yaml",
	".go":    "text/x-go",
	".java":  "text/x-java",
	".py":    "text/x-python",
	".c":     "text/x-c",
	".cpp":   "text/x-c++",
	".h":     "text/x-c-header",
	".sh":    "application/x-sh",
	".sql":   "application/sql",
	".php":   "text/x-php",
	".rb":    "text/x-ruby",
	".swift": "text/x-swift",
	".kt":    "text/x-kotlin",
	".rs":    "text/x-rust",

	// 压缩文件
	".zip": "application/zip",
	".rar": "application/x-rar-compressed",
	".7z":  "application/x-7z-compressed",
	".tar": "application/x-tar",
	".gz":  "application/gzip",
	".bz2": "application/x-bzip2",
	".xz":  "application/x-xz",

	// 字体
	".ttf":   "font/ttf",
	".otf":   "font/otf",
	".woff":  "font/woff",
	".woff2": "font/woff2",
	".eot":   "application/vnd.ms-fontobject",

	// 其他
	".exe": "application/x-msdownload",
	".dmg": "application/x-apple-diskimage",
	".pkg": "application/x-newton-compatible-pkg",
	".deb": "application/x-debian-package",
	".rpm": "application/x-rpm",
	".apk": "application/vnd.android.package-archive",
	".ipa": "application/x-itunes-ipa",
}

// GetContentType 根据文件扩展名获取 Content-Type
func GetContentType(filePath string) string {
	ext := strings.ToLower(filepath.Ext(filePath))
	if contentType, ok := ContentTypeMap[ext]; ok {
		return contentType
	}
	// 默认类型
	return "application/octet-stream"
}

// AccountConfig 账号配置
type AccountConfig struct {
	AccessKey string `json:"accessKey"`
	SecretKey string `json:"secretKey"`
	Region    string `json:"region"`
	Endpoint  string `json:"endpoint,omitempty"`
	// Bucket 账号组里的「指定 Bucket」（无 ListAllMyBuckets 权限时使用）。
	// TestConnection 用它来判断能否走桶级探测，避免误报权限错误。
	Bucket string `json:"bucket,omitempty"`
}

// BucketInfo Bucket 信息
type BucketInfo struct {
	Name         string `json:"name"`
	CreationDate string `json:"creationDate,omitempty"`
}

// ObjectInfo 对象信息
type ObjectInfo struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	LastModified string `json:"lastModified"`
	ETag         string `json:"etag,omitempty"`
	StorageClass string `json:"storageClass,omitempty"`
	ContentType  string `json:"contentType,omitempty"`
	IsFolder     bool   `json:"isFolder"`
}

// ListObjectsResponse 列出对象的响应
type ListObjectsResponse struct {
	Objects           []ObjectInfo `json:"objects"`
	Prefixes          []string     `json:"prefixes"`
	ContinuationToken string       `json:"continuationToken,omitempty"`
	IsTruncated       bool         `json:"isTruncated"`
}

// UploadProgress 上传进度回调
type UploadProgress struct {
	TaskID     string  `json:"taskId"`
	FileName   string  `json:"fileName"`
	BytesSent  int64   `json:"bytesSent"`
	TotalBytes int64   `json:"totalBytes"`
	Percentage float64 `json:"percentage"`
	Speed      int64   `json:"speed"` // bytes/s
}

// S3Service S3 服务
type S3Service struct {
	sessions sync.Map // map[string]*session.Session
}

// NewS3Service 创建 S3 服务实例
func NewS3Service() *S3Service {
	return &S3Service{}
}

// getSession 获取或创建 session
func (s *S3Service) getSession(config AccountConfig) (*session.Session, error) {
	key := fmt.Sprintf("%s:%s:%s", config.AccessKey, config.Region, config.Endpoint)

	if cached, ok := s.sessions.Load(key); ok {
		return cached.(*session.Session), nil
	}

	awsConfig := &aws.Config{
		Region:      aws.String(config.Region),
		Credentials: credentials.NewStaticCredentials(config.AccessKey, config.SecretKey, ""),
	}

	if config.Endpoint != "" {
		awsConfig.Endpoint = aws.String(config.Endpoint)
		awsConfig.S3ForcePathStyle = aws.Bool(true)
	}

	sess, err := session.NewSession(awsConfig)
	if err != nil {
		return nil, fmt.Errorf("创建 AWS session 失败: %w", err)
	}

	s.sessions.Store(key, sess)
	return sess, nil
}

// TestConnection 测试连接
//
// 探测方式按 AK 的权限范围自适应：
//   - 配置了「指定 Bucket」：用 ListObjects(MaxKeys=1) 探活，只需要桶级 s3:ListBucket，
//     不要求账号级 s3:ListAllMyBuckets（只读/只写类 AK 通常没有这个权限）
//   - 未配置 Bucket：只能调 ListBuckets，此时缺 s3:ListAllMyBuckets 要明确提示，
//     而不是丢一个裸的 AccessDenied 出去
func (s *S3Service) TestConnection(config AccountConfig) error {
	sess, err := s.getSession(config)
	if err != nil {
		return err
	}

	svc := s3.New(sess)

	if bucket := strings.TrimSpace(config.Bucket); bucket != "" {
		return testBucketAccess(svc, bucket)
	}

	if _, err = svc.ListBuckets(&s3.ListBucketsInput{}); err != nil {
		if isAccessDenied(err) {
			return fmt.Errorf("该 AK 没有 s3:ListAllMyBuckets 权限，无法列出 Bucket 列表。" +
				"这是账号级权限，桶级策略给不了；请在账号组里填写「指定 Bucket」后重试")
		}
		return fmt.Errorf("连接测试失败: %w", err)
	}

	return nil
}

// testBucketAccess 用桶级只读操作验证连通性与权限，不需要账号级权限
func testBucketAccess(svc *s3.S3, bucket string) error {
	_, err := svc.ListObjects(&s3.ListObjectsInput{
		Bucket:  aws.String(bucket),
		MaxKeys: aws.Int64(1),
	})
	if err == nil {
		return nil
	}

	if isAccessDenied(err) {
		return fmt.Errorf("凭据有效，但当前 AK 缺少桶 %q 的 s3:ListBucket 权限", bucket)
	}
	// 桶不存在、Region 不匹配、网络异常等都走这里，保留原始错误便于排查
	return fmt.Errorf("测试桶 %q 失败: %w", bucket, err)
}

// isAccessDenied 判断是否为权限不足（AccessDenied）
func isAccessDenied(err error) bool {
	var awsErr awserr.Error
	if errors.As(err, &awsErr) && awsErr.Code() == "AccessDenied" {
		return true
	}
	return strings.Contains(err.Error(), "AccessDenied")
}

// ListBuckets 列出所有 Bucket
func (s *S3Service) ListBuckets(config AccountConfig) ([]BucketInfo, error) {
	sess, err := s.getSession(config)
	if err != nil {
		return nil, err
	}

	svc := s3.New(sess)
	result, err := svc.ListBuckets(&s3.ListBucketsInput{})
	if err != nil {
		return nil, fmt.Errorf("列出 Bucket 失败: %w", err)
	}

	buckets := make([]BucketInfo, 0, len(result.Buckets))
	for _, b := range result.Buckets {
		info := BucketInfo{
			Name: aws.StringValue(b.Name),
		}
		if b.CreationDate != nil {
			info.CreationDate = b.CreationDate.Format(time.RFC3339)
		}
		buckets = append(buckets, info)
	}

	return buckets, nil
}

// ListObjects 列出对象
func (s *S3Service) ListObjects(config AccountConfig, bucket, prefix, continuationToken string, maxKeys int) (*ListObjectsResponse, error) {
	return s.listObjectsInternal(config, bucket, prefix, continuationToken, maxKeys, true)
}

// ListAllObjects 递归列出所有对象（不使用 delimiter，用于删除文件夹）
func (s *S3Service) ListAllObjects(config AccountConfig, bucket, prefix, continuationToken string, maxKeys int) (*ListObjectsResponse, error) {
	return s.listObjectsInternal(config, bucket, prefix, continuationToken, maxKeys, false)
}

// listObjectsInternal 内部列出对象方法
func (s *S3Service) listObjectsInternal(config AccountConfig, bucket, prefix, continuationToken string, maxKeys int, useDelimiter bool) (*ListObjectsResponse, error) {
	sess, err := s.getSession(config)
	if err != nil {
		return nil, err
	}

	svc := s3.New(sess)

	input := &s3.ListObjectsV2Input{
		Bucket:  aws.String(bucket),
		Prefix:  aws.String(prefix),
		MaxKeys: aws.Int64(int64(maxKeys)),
	}

	if useDelimiter {
		input.Delimiter = aws.String("/")
	}

	if continuationToken != "" {
		input.ContinuationToken = aws.String(continuationToken)
	}

	result, err := svc.ListObjectsV2(input)
	if err != nil {
		return nil, fmt.Errorf("列出对象失败: %w", err)
	}

	response := &ListObjectsResponse{
		Objects:     make([]ObjectInfo, 0),
		Prefixes:    make([]string, 0),
		IsTruncated: aws.BoolValue(result.IsTruncated),
	}

	if result.NextContinuationToken != nil {
		response.ContinuationToken = *result.NextContinuationToken
	}

	// 添加文件夹（公共前缀）- 仅在使用 delimiter 时
	if useDelimiter {
		for _, p := range result.CommonPrefixes {
			prefixStr := aws.StringValue(p.Prefix)
			response.Objects = append(response.Objects, ObjectInfo{
				Key:      prefixStr,
				IsFolder: true,
			})
			response.Prefixes = append(response.Prefixes, prefixStr)
		}
	}

	// 添加文件
	for _, obj := range result.Contents {
		key := aws.StringValue(obj.Key)
		// 跳过与 prefix 完全相同的对象（目录本身）
		if key == prefix {
			continue
		}

		info := ObjectInfo{
			Key:      key,
			Size:     aws.Int64Value(obj.Size),
			ETag:     strings.Trim(aws.StringValue(obj.ETag), "\""),
			IsFolder: false,
		}
		if obj.LastModified != nil {
			info.LastModified = obj.LastModified.Format(time.RFC3339)
		}
		if obj.StorageClass != nil {
			info.StorageClass = *obj.StorageClass
		}
		response.Objects = append(response.Objects, info)
	}

	return response, nil
}

// GetPresignedURL 获取预签名 URL（用于预览/下载）
func (s *S3Service) GetPresignedURL(config AccountConfig, bucket, key string, expireMinutes int) (string, error) {
	sess, err := s.getSession(config)
	if err != nil {
		return "", err
	}

	svc := s3.New(sess)

	req, _ := svc.GetObjectRequest(&s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})

	url, err := req.Presign(time.Duration(expireMinutes) * time.Minute)
	if err != nil {
		return "", fmt.Errorf("生成预签名 URL 失败: %w", err)
	}

	return url, nil
}

// HeadObjectResult 获取对象元信息的结果
type HeadObjectResult struct {
	ContentType   string
	ContentLength int64
	LastModified  string
	ETag          string
	StorageClass  string
}

// HeadObject 获取对象元信息（用于显示 Content-Type 等）
func (s *S3Service) HeadObject(config AccountConfig, bucket, key string) (*HeadObjectResult, error) {
	sess, err := s.getSession(config)
	if err != nil {
		return nil, err
	}

	svc := s3.New(sess)

	result, err := svc.HeadObject(&s3.HeadObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		return nil, fmt.Errorf("获取对象元信息失败: %w", err)
	}

	response := &HeadObjectResult{
		ContentLength: aws.Int64Value(result.ContentLength),
		ETag:          strings.Trim(aws.StringValue(result.ETag), "\""),
		StorageClass:  aws.StringValue(result.StorageClass),
	}
	if result.ContentType != nil {
		response.ContentType = *result.ContentType
	}
	if result.LastModified != nil {
		response.LastModified = result.LastModified.Format(time.RFC3339)
	}

	return response, nil
}

// UploadFile 上传单个文件
func (s *S3Service) UploadFile(config AccountConfig, bucket, key, localPath string, progressCallback func(UploadProgress)) error {
	sess, err := s.getSession(config)
	if err != nil {
		return err
	}

	// 先检查文件信息
	fileInfo, err := os.Stat(localPath)
	if err != nil {
		return fmt.Errorf("获取文件信息失败: %w", err)
	}

	// 检查是否是目录
	if fileInfo.IsDir() {
		return fmt.Errorf("不能直接上传目录，请使用上传文件夹功能: %s", localPath)
	}

	file, err := os.Open(localPath)
	if err != nil {
		return fmt.Errorf("打开文件失败: %w", err)
	}
	defer file.Close()

	// 使用 s3manager 上传（自动处理分片）
	uploader := s3manager.NewUploader(sess, func(u *s3manager.Uploader) {
		u.PartSize = 5 * 1024 * 1024 // 5MB per part
		u.Concurrency = 3
	})

	// 包装 reader 以跟踪进度
	reader := &progressReader{
		reader:     file,
		totalSize:  fileInfo.Size(),
		fileName:   filepath.Base(localPath),
		onProgress: progressCallback,
		startTime:  time.Now(),
	}

	// 根据文件扩展名获取 Content-Type
	contentType := GetContentType(localPath)

	_, err = uploader.Upload(&s3manager.UploadInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        reader,
		ContentType: aws.String(contentType),
		ACL:         aws.String("public-read"),
	})

	if err != nil {
		// 尝试提取更详细的错误信息
		if awsErr, ok := err.(awserr.Error); ok {
			return fmt.Errorf("S3 错误 [%s]: %s", awsErr.Code(), awsErr.Message())
		}
		return fmt.Errorf("上传失败: %w", err)
	}

	return nil
}

// DeleteObject 删除对象
func (s *S3Service) DeleteObject(config AccountConfig, bucket, key string) error {
	sess, err := s.getSession(config)
	if err != nil {
		return err
	}

	svc := s3.New(sess)

	_, err = svc.DeleteObject(&s3.DeleteObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})

	if err != nil {
		return fmt.Errorf("删除对象失败: %w", err)
	}

	return nil
}

// DeleteObjects 批量删除对象
func (s *S3Service) DeleteObjects(config AccountConfig, bucket string, keys []string) error {
	sess, err := s.getSession(config)
	if err != nil {
		return err
	}

	svc := s3.New(sess)

	objects := make([]*s3.ObjectIdentifier, len(keys))
	for i, key := range keys {
		objects[i] = &s3.ObjectIdentifier{Key: aws.String(key)}
	}

	_, err = svc.DeleteObjects(&s3.DeleteObjectsInput{
		Bucket: aws.String(bucket),
		Delete: &s3.Delete{
			Objects: objects,
			Quiet:   aws.Bool(true),
		},
	})

	if err != nil {
		return fmt.Errorf("批量删除对象失败: %w", err)
	}

	return nil
}

// CreateFolder 创建文件夹（空对象）
func (s *S3Service) CreateFolder(config AccountConfig, bucket, prefix string) error {
	sess, err := s.getSession(config)
	if err != nil {
		return err
	}

	svc := s3.New(sess)

	// 确保前缀以 / 结尾
	if !strings.HasSuffix(prefix, "/") {
		prefix += "/"
	}

	_, err = svc.PutObject(&s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(prefix),
		Body:   strings.NewReader(""),
	})

	if err != nil {
		return fmt.Errorf("创建文件夹失败: %w", err)
	}

	return nil
}

// progressReader 进度读取器
type progressReader struct {
	reader     io.Reader
	totalSize  int64
	bytesRead  int64
	fileName   string
	onProgress func(UploadProgress)
	startTime  time.Time
	lastReport time.Time
}

func (r *progressReader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)
	if n > 0 {
		r.bytesRead += int64(n)

		// 限制回调频率（每 100ms 最多一次）
		now := time.Now()
		if now.Sub(r.lastReport) >= 100*time.Millisecond || err == io.EOF {
			r.lastReport = now

			elapsed := now.Sub(r.startTime).Seconds()
			var speed int64
			if elapsed > 0 {
				speed = int64(float64(r.bytesRead) / elapsed)
			}

			if r.onProgress != nil {
				r.onProgress(UploadProgress{
					FileName:   r.fileName,
					BytesSent:  r.bytesRead,
					TotalBytes: r.totalSize,
					Percentage: float64(r.bytesRead) / float64(r.totalSize) * 100,
					Speed:      speed,
				})
			}
		}
	}
	return n, err
}
