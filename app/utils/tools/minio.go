package tools

import (
	"context"
	"fmt"
	"io/ioutil"
	"log"
	"strings"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// func main() {
// 	c := NewClient()
// 	c.checkBucket()
// 	c.UpLoadFile(c.targetFilePath)
// }

type MinioClient struct {
	Client         *minio.Client
	BucketName     string
	TargetFilePath string
	UseSSL         bool
	Location       string
}

func NewMinioClient(endpoint, accessKeyID, secretAccessKey, bucketName string) *MinioClient {
	// var endpoint = "35.xxx.xxx.xxx:9000"                             //minio地址
	// var accessKeyID = "AKIAIOSFODNN7EXAMPLE"                         //账号
	// var secretAccessKey = "wJalrXUtnFEMI/K7MDENG/bPxRfiCYEXAMPLEKEY" //密码
	var useSSL = false //使用http或https
	target, err := minio.New(endpoint,
		&minio.Options{Creds: credentials.NewStaticV4(accessKeyID, secretAccessKey, ""),
			Secure: useSSL,
		})
	if err != nil {
		fmt.Println(err)
		log.Fatalln(err)
		return nil
	}
	minioClient := &MinioClient{
		Client:         target,
		BucketName:     bucketName,                                      //目标bucket
		Location:       "cn-north-1",                                    //放在哪个地方，这里为中国
		TargetFilePath: "/Users/emao/work_space/UU/Build/Full/0_0_1_17", //资源文件夹的路径
	}
	minioClient.checkBucket()
	return minioClient
}

// checkBucket 检测目标bucket是否存在，不存在就创建一个
func (c *MinioClient) checkBucket() {
	// isExists, err := c.Client.BucketExists(context.Background(), c.BucketName)
	// if err != nil {
	// 	log.Println("check bucket exist error ")
	// 	fmt.Println(err)
	// 	return
	// }

	// if !isExists {
	// 	err2 := c.Client.MakeBucket(context.Background(), c.BucketName, c.Location)
	// 	if err2 != nil {
	// 		log.Println("MakeBucket error ")
	// 		fmt.Println(err2)
	// 		return
	// 	}
	// 	log.Printf("Successfully created %s\n", c.BucketName)
	// }
}

// UpLoadFile 将整个目录都上传,遍历所有文件夹及子文件夹上传
func (c *MinioClient) UpLoadFile(path string) {
	rd, _ := ioutil.ReadDir(path)
	for _, fi := range rd {
		if fi.IsDir() {
			c.UpLoadFile(path + "/" + fi.Name())
		} else {
			if strings.Index(fi.Name(), ".dat") > 0 {
				fullPath := path + "/" + fi.Name()
				rawPathLength := len(c.TargetFilePath)
				objectName := fullPath[rawPathLength:]
				log.Printf("fullPath=%s  ,objectName=%s\n", fullPath, objectName)
				n, err := c.Client.FPutObject(context.Background(), c.BucketName, objectName, fullPath, minio.PutObjectOptions{
					ContentType: "",
				})
				if err != nil {
					fmt.Println(err)
					return
				}
				fmt.Println("Successfully uploaded bytes: ", n)
			}
		}
	}
}
