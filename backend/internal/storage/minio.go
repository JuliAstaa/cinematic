// Package storage keeps film files in MinIO, or any other S3-compatible service.
package storage

import (
	"context"
	"fmt"
	"io"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"cinematheque/internal/config"
)

type Bucket struct {
	client *minio.Client
	name   string
}

// Open checks that the bucket can be reached with the given keys. It never creates one.
func Open(ctx context.Context, c config.ObjectStore) (*Bucket, error) {
	client, err := minio.New(c.Endpoint, &minio.Options{Creds: credentials.NewStaticV4(c.AccessKey, c.SecretKey, ""), Secure: c.TLS})
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	found, err := client.BucketExists(ctx, c.Bucket)
	if err != nil {
		return nil, err
	}
	if !found {
		return nil, fmt.Errorf("bucket %q does not exist", c.Bucket)
	}
	return &Bucket{client, c.Bucket}, nil
}

// Put streams a file of known size. MinIO only shows an object once all of it has arrived.
func (b *Bucket) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	_, err := b.client.PutObject(ctx, b.name, key, r, size, minio.PutObjectOptions{ContentType: contentType, PartSize: partSize(size)})
	return err
}

// partSize keeps memory use low (one part is held at a time) within S3's 10,000-part limit.
func partSize(size int64) uint64 {
	const mib = 1 << 20
	return uint64(max(16, size/(9_000*mib)+1)) * mib
}

func (b *Bucket) Open(ctx context.Context, key string) (io.ReadSeekCloser, error) {
	o, err := b.client.GetObject(ctx, b.name, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	if _, err := o.Stat(); err != nil { // GetObject itself does not contact the server
		o.Close()
		return nil, err
	}
	return o, nil
}

// Link signs an address for FFmpeg, which reads the file itself. It stays on the server.
func (b *Bucket) Link(ctx context.Context, key string) (string, error) {
	u, err := b.client.PresignedGetObject(ctx, b.name, key, 24*time.Hour, nil)
	if err != nil {
		return "", err
	}
	return u.String(), nil
}

func (b *Bucket) Delete(ctx context.Context, key string) error {
	return b.client.RemoveObject(ctx, b.name, key, minio.RemoveObjectOptions{})
}
