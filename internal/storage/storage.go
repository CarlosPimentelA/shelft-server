package storage

import (
	"context"
	"fmt"
	"io"
	"os"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/feature/s3/transfermanager"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type StorageClient struct {
	s3                    *s3.Client
	bucket                string
	transfermanagerClient *transfermanager.Client
	presignClient         *s3.PresignClient
}

func NewStorageClient(ctx context.Context, bucket string) (*StorageClient, error) {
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

	tmClient := transfermanager.New(s3Client, func(o *transfermanager.Options) {
		o.PartSizeBytes = 64 * 1024 * 1024
		o.Concurrency = 3
	})

	presignClient := s3.NewPresignClient(s3Client)
	return &StorageClient{s3: s3Client, bucket: bucket, transfermanagerClient: tmClient, presignClient: presignClient}, nil
}

func (s *StorageClient) UploadFile(ctx context.Context, file io.Reader, key string) error {
	tmClient := transfermanager.New(s.s3, func(o *transfermanager.Options) {
		o.PartSizeBytes = 64 * 1024 * 1024
		o.Concurrency = 3
	})

	_, err := tmClient.UploadObject(ctx, &transfermanager.UploadObjectInput{
		Bucket: &s.bucket,
		Key:    aws.String(key),
		Body:   file,
	})

	if err != nil {
		return err
	}

	return nil
}

func (s *StorageClient) DeleteFile(ctx context.Context, storagePath string) error {
	_, err := s.s3.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: &s.bucket,
		Key:    &storagePath,
	})

	if err != nil {
		return err
	}
	return nil
}

func (s *StorageClient) PresignGetURL(ctx context.Context, bucket, storagePath string, expiry time.Duration) (string, error) {
	req, err := s.presignClient.PresignGetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(storagePath),
	}, s3.WithPresignExpires(expiry))
	if err != nil {
		return "", fmt.Errorf("presigning url: %w", err)
	}

	return req.URL, nil
}
