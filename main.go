package main

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

var (
	endpoint  = getEnv("S3_ENDPOINT", "http://localhost:9000")
	accessKey = getEnv("S3_ACCESS_KEY", "rustfsadmin")
	secretKey = getEnv("S3_SECRET_KEY", "rustfsadmin")
	region    = getEnv("S3_REGION", "us-east-1")
	bucket    = getEnv("S3_BUCKET", "test")
)

func main() {
	fmt.Println(endpoint, accessKey, secretKey)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := s3.New(s3.Options{
		BaseEndpoint: aws.String(endpoint),
		Region:       region,
		Credentials:  credentials.NewStaticCredentialsProvider(accessKey, secretKey, ""),
		UsePathStyle: true,
	})

	fmt.Printf("Connecting to %s ...\n\n", endpoint)

	_, err := client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
	})

	var owned *types.BucketAlreadyOwnedByYou
	var exists *types.BucketAlreadyExists

	switch {
	case err == nil:
		fmt.Printf("Created bucket %q\n", bucket)
	case errors.As(err, &owned), errors.As(err, &exists):
		fmt.Printf("Bucket %q already exists\n", bucket)
	default:
		log.Fatalf("Create bucket error: %+v", err)
	}

	key := "test.txt"
	body := []byte("This is just a test file content")

	_, err = client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(key),
		Body:        bytes.NewReader(body),
		ContentType: aws.String("text/plain"),
	})
	if err != nil {
		log.Fatalf("Put object error: %+v", err)
	}

	fmt.Printf("Uploaded %q (%d bytes) to %q bucket", key, len(body), bucket)

	list, err := client.ListObjectsV2(ctx, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		log.Fatalf("List objects error: %+v", err)
	}

	fmt.Printf("Objects in %q: \n", bucket)
	for _, obj := range list.Contents {
		fmt.Printf("   - %s (%d bytes)\n", aws.ToString(obj.Key), aws.ToInt64(obj.Size))
	}

	out, err := client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		log.Fatalf("Get object error: %+v", err)
	}
	defer out.Body.Close()

	data, err := io.ReadAll(out.Body)
	if err != nil {
		log.Fatalf("Read all error: %+v", err)
	}

	fmt.Printf("Downloaded %q: %s\n", key, data)
}

func getEnv(k, fb string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}

	return fb
}
