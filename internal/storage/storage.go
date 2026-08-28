package storage

import (
	"context"
	"fmt"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type StorageClient struct {
	s3     *s3.Client
	bucket string
}

func NewS3Client(ctx context.Context, bucket string) (*StorageClient, error) {
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion(os.Getenv("DB_REGION")),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(os.Getenv("SECRET_ID_SUPABASE_S3"), os.Getenv("SECRET_ACCESS_SUPABASE_S3"), "")))

	if err != nil {
		fmt.Println("Couldn't load default configuration.")
		fmt.Println(err)
		return nil, err
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(os.Getenv("SUPABASE_STORAGE_URL"))
		o.UsePathStyle = true
	})

	return &StorageClient{s3: s3Client, bucket: bucket}, nil
}
