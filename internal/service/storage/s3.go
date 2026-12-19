package storage

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
)

const (
	OptionLogin    = "login"
	OptionPassword = "password"
	OptionEndpoint = "endpoint"
	OptionRegion   = "region"
	OptionBucket   = "bucket"
	OptionPrefix   = "prefix"
)

type s3Adapter struct {
	s3     *s3.Client
	bucket string
	prefix string
}

func newS3Adapter(options map[string]string) *s3Adapter {
	login := options[OptionLogin]
	password := options[OptionPassword]
	endpoint := options[OptionEndpoint]
	region := options[OptionRegion]

	var optFns []func(*config.LoadOptions) error
	if region != "" {
		optFns = append(optFns, config.WithRegion(region))
	}
	if login != "" || password != "" {
		optFns = append(optFns, config.WithCredentialsProvider(
			credentials.NewStaticCredentialsProvider(login, password, ""),
		))
	}

	cfg, err := config.LoadDefaultConfig(context.Background(), optFns...)
	if err != nil {
		panic(err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != "" {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		}
	})

	return &s3Adapter{
		s3:     client,
		bucket: options[OptionBucket],
		prefix: options[OptionPrefix],
	}
}

func (a *s3Adapter) IsRegularFile(pathname string) (bool, error) {
	items, err := a.ListItems(path.Dir(pathname))
	if err != nil {
		return false, err
	}

	_, filename := path.Split(pathname)

	for _, v := range items {
		if v.Name == filename || v.Name == filename+"/" {
			return !v.IsDir, nil
		}
	}

	return false, os.ErrNotExist
}

func (a *s3Adapter) ListItems(pathname string) ([]fileInfo, error) {
	prefix := a.fullname(pathname) + "/"

	paginator := s3.NewListObjectsV2Paginator(a.s3, &s3.ListObjectsV2Input{
		Bucket:    &a.bucket,
		Delimiter: aws.String("/"),
		Prefix:    &prefix,
	})

	result := []fileInfo{}
	for paginator.HasMorePages() {
		out, err := paginator.NextPage(context.Background())
		if err != nil {
			if _, ok := errors.AsType[*types.NoSuchBucket](err); ok {
				return nil, fs.ErrNotExist
			}
			return nil, fmt.Errorf("failed to list items at %s: %w", pathname, err)
		}

		for _, v := range out.CommonPrefixes {
			result = append(result, fileInfo{
				IsDir:   true,
				Name:    strings.Replace(*v.Prefix, prefix, "", 1),
				Size:    0,
				ModTime: time.Now(),
			})
		}

		for _, v := range out.Contents {
			result = append(result, fileInfo{
				IsDir:   false,
				Name:    strings.Replace(*v.Key, prefix, "", 1),
				Size:    *v.Size,
				ModTime: *v.LastModified,
			})
		}
	}

	return result, nil
}

func (a *s3Adapter) Read(pathname string) (io.ReadCloser, error) {
	resp, err := a.s3.GetObject(context.Background(), &s3.GetObjectInput{
		Bucket: &a.bucket,
		Key:    aws.String(a.fullname(pathname)),
	})
	if err != nil {
		var nsk *types.NoSuchKey
		var nsb *types.NoSuchBucket
		if errors.As(err, &nsk) || errors.As(err, &nsb) {
			return nil, fs.ErrNotExist
		}
		return nil, fmt.Errorf("failed to read file at %s: %w", pathname, err)
	}

	return resp.Body, nil
}

func (a *s3Adapter) Write(pathname string, r io.Reader) error {
	tmp, err := os.CreateTemp("", "aws-")
	if err != nil {
		return fmt.Errorf("failed to create temporary file: %w", err)
	}
	defer func() {
		_ = tmp.Close()
		_ = os.Remove(tmp.Name())
	}()

	_, err = io.Copy(tmp, r)
	if err != nil {
		return fmt.Errorf("failed to write temporary file: %w", err)
	}

	_, err = tmp.Seek(0, 0)
	if err != nil {
		return fmt.Errorf("failed to seek temporary file: %w", err)
	}

	_, err = a.s3.PutObject(context.Background(), &s3.PutObjectInput{
		Body:   tmp,
		Bucket: &a.bucket,
		Key:    aws.String(a.fullname(pathname)),
	})

	if err != nil {
		return fmt.Errorf("failed to write file at %s: %w", pathname, err)
	}

	return nil
}

func (a *s3Adapter) fullname(pathname string) string {
	return path.Join(a.prefix, pathname)
}
