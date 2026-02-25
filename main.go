package main

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"net/http"
	"path/filepath"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

func newMinioClient() *minio.Client {
	//endpoint := "localhost:9000"
	endpoint := "117.21.14.222:8888"
	//accessKeyID := "minioadmin"
	accessKeyID := "r2DmzFwbb5CyEPOSIam3"
	//secretAccessKey := "minioadmin"
	secretAccessKey := "M5FewJuPdfS8BrUMzI1i0FYqeW3jMMkWFUMPotxJ"
	useSSL := false // 根据实际情况设置是否使用HTTPS

	// 初始化minio client对象
	minioClient, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
		Secure: useSSL,
	})
	if err != nil {
		log.Fatalf("创建MinIO客户端失败: %v", err)
	}

	return minioClient
}

func uploadImageHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "仅支持POST方法", http.StatusMethodNotAllowed)
		return
	}

	// 创建一个多部分表单解析器
	err := r.ParseMultipartForm(32 << 20) // 限制最大为32MB，按需调整
	if err != nil {
		http.Error(w, "解析表单失败", http.StatusBadRequest)
		return
	}

	// 获取文件
	file, header, err := r.FormFile("file") // 假设表单中的文件字段名为"file"
	if err != nil {
		http.Error(w, "读取文件失败", http.StatusBadRequest)
		return
	}
	defer file.Close()

	// 使用之前创建的MinIO客户端
	minioClient := newMinioClient()
	//bucketName := "yunji-cms"
	bucketName := "data1"
	//objectName := "images/" + randomString(10) + filepath.Ext(header.Filename) // 保留原始文件扩展名
	objectName := randomString(10) + filepath.Ext(header.Filename) // 保留原始文件扩展名

	// 上传对象到MinIO
	_, err = minioClient.PutObject(context.Background(), bucketName, objectName, file, header.Size, minio.PutObjectOptions{ContentType: header.Header.Get("Content-Type")})
	if err != nil {
		http.Error(w, "上传图片失败: "+err.Error(), http.StatusInternalServerError)
		return
	}

	presignedURL, err := minioClient.PresignedGetObject(context.Background(), bucketName, objectName, time.Minute*60, nil)
	if err != nil {
		log.Fatal(err)
	}
	//fmt.Println(presignedURL)
	fmt.Fprintf(w, "图片上传成功，对象名: %s", presignedURL)
}

// 生成随机字符串的简单示例
func randomString(n int) string {
	const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

func main() {
	http.HandleFunc("/upload", uploadImageHandler)

	fmt.Println("图片上传服务已启动，监听端口:8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
