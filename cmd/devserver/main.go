// 开发模式 HTTP 服务器
// 为浏览器前端提供真实的 S3 API
package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"s3-upload-mac/internal/s3service"
)

var s3Service = s3service.NewS3Service()

func main() {
	// CORS 中间件
	cors := func(next http.HandlerFunc) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Access-Control-Allow-Methods", "GET, POST, DELETE, OPTIONS")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			if r.Method == "OPTIONS" {
				w.WriteHeader(http.StatusOK)
				return
			}
			next(w, r)
		}
	}

	// JSON 响应辅助函数
	jsonResponse := func(w http.ResponseWriter, data interface{}) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(data)
	}

	jsonError := func(w http.ResponseWriter, err error, code int) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(code)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
	}

	// 解析账号配置
	parseConfig := func(r *http.Request) (s3service.AccountConfig, error) {
		var config s3service.AccountConfig
		if err := json.NewDecoder(r.Body).Decode(&config); err != nil {
			return config, err
		}
		return config, nil
	}

	// 测试连接
	http.HandleFunc("/api/test-connection", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		config, err := parseConfig(r)
		if err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if err := s3Service.TestConnection(config); err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]bool{"success": true})
	}))

	// 列出 Bucket
	http.HandleFunc("/api/list-buckets", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		config, err := parseConfig(r)
		if err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		buckets, err := s3Service.ListBuckets(config)
		if err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, buckets)
	}))

	// 列出对象
	http.HandleFunc("/api/list-objects", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config            s3service.AccountConfig `json:"config"`
			Bucket            string                  `json:"bucket"`
			Prefix            string                  `json:"prefix"`
			ContinuationToken string                  `json:"continuationToken"`
			MaxKeys           int                     `json:"maxKeys"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if req.MaxKeys <= 0 {
			req.MaxKeys = 100
		}
		result, err := s3Service.ListObjects(req.Config, req.Bucket, req.Prefix, req.ContinuationToken, req.MaxKeys)
		if err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, result)
	}))

	// 递归列出所有对象（用于删除文件夹）
	http.HandleFunc("/api/list-all-objects", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config            s3service.AccountConfig `json:"config"`
			Bucket            string                  `json:"bucket"`
			Prefix            string                  `json:"prefix"`
			ContinuationToken string                  `json:"continuationToken"`
			MaxKeys           int                     `json:"maxKeys"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if req.MaxKeys <= 0 {
			req.MaxKeys = 1000
		}
		result, err := s3Service.ListAllObjects(req.Config, req.Bucket, req.Prefix, req.ContinuationToken, req.MaxKeys)
		if err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, result)
	}))

	// 获取预签名 URL
	http.HandleFunc("/api/presigned-url", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config        s3service.AccountConfig `json:"config"`
			Bucket        string                  `json:"bucket"`
			Key           string                  `json:"key"`
			ExpireMinutes int                     `json:"expireMinutes"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if req.ExpireMinutes <= 0 {
			req.ExpireMinutes = 60
		}
		url, err := s3Service.GetPresignedURL(req.Config, req.Bucket, req.Key, req.ExpireMinutes)
		if err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]string{"url": url})
	}))

	// 删除对象
	http.HandleFunc("/api/delete-object", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config s3service.AccountConfig `json:"config"`
			Bucket string                  `json:"bucket"`
			Key    string                  `json:"key"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if err := s3Service.DeleteObject(req.Config, req.Bucket, req.Key); err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]bool{"success": true})
	}))

	// 批量删除对象
	http.HandleFunc("/api/delete-objects", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config s3service.AccountConfig `json:"config"`
			Bucket string                  `json:"bucket"`
			Keys   []string                `json:"keys"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if err := s3Service.DeleteObjects(req.Config, req.Bucket, req.Keys); err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]bool{"success": true})
	}))

	// 创建文件夹
	http.HandleFunc("/api/create-folder", cors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		var req struct {
			Config s3service.AccountConfig `json:"config"`
			Bucket string                  `json:"bucket"`
			Prefix string                  `json:"prefix"`
		}
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			jsonError(w, err, http.StatusBadRequest)
			return
		}
		if err := s3Service.CreateFolder(req.Config, req.Bucket, req.Prefix); err != nil {
			jsonError(w, err, http.StatusInternalServerError)
			return
		}
		jsonResponse(w, map[string]bool{"success": true})
	}))

	port := 8080
	fmt.Printf("开发服务器启动在 http://localhost:%d\n", port)
	fmt.Println("前端可以通过 HTTP 调用真实 S3 API")
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", port), nil))
}
