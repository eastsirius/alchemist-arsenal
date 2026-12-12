package objectstore

import (
	"context"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

// Store 是对象存储抽象。
type Store interface {
	Name() string
	Ping(ctx context.Context) error
	Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// New 根据配置创建对象存储并做可用性检查。
func New(cfg config.Config) (Store, error) {
	switch cfg.ObjectStore {
	case "s3":
		s := &s3Store{cfg: cfg.S3}
		if err := s.Ping(context.Background()); err != nil {
			return nil, fmt.Errorf("S3 对象存储初始化失败: %w", err)
		}
		return s, nil
	default:
		s := &localStore{dir: cfg.ObjectLocal}
		if err := s.Ping(context.Background()); err != nil {
			return nil, fmt.Errorf("本地对象存储初始化失败: %w", err)
		}
		return s, nil
	}
}

type localStore struct {
	dir string
}

func (s *localStore) Name() string { return "local" }

func (s *localStore) Ping(_ context.Context) error {
	if err := os.MkdirAll(s.dir, 0o755); err != nil {
		return err
	}
	f, err := os.CreateTemp(s.dir, ".ping-*")
	if err != nil {
		return err
	}
	name := f.Name()
	_ = f.Close()
	return os.Remove(name)
}

func (s *localStore) objectPath(key string) (string, error) {
	clean := path.Clean("/" + key)
	rel := strings.TrimPrefix(clean, "/")
	if rel == "" || rel == "." || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("非法对象 key: %q", key)
	}
	return filepath.Join(s.dir, filepath.FromSlash(rel)), nil
}

func (s *localStore) Put(_ context.Context, key string, r io.Reader, size int64, _ string) error {
	target, err := s.objectPath(key)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(target), ".tmp-*")
	if err != nil {
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName)

	written, err := io.Copy(tmp, r)
	if err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if size >= 0 && written != size {
		return fmt.Errorf("对象大小不一致: 期望 %d，实际 %d", size, written)
	}
	return os.Rename(tmpName, target)
}

func (s *localStore) Get(_ context.Context, key string) (io.ReadCloser, error) {
	target, err := s.objectPath(key)
	if err != nil {
		return nil, err
	}
	return os.Open(target)
}

func (s *localStore) Delete(_ context.Context, key string) error {
	target, err := s.objectPath(key)
	if err != nil {
		return err
	}
	if err := os.Remove(target); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

type s3Store struct {
	cfg config.S3Config
}

func (s *s3Store) Name() string { return "s3" }

func (s *s3Store) client() (*minio.Client, error) {
	endpoint := strings.TrimPrefix(strings.TrimPrefix(s.cfg.Endpoint, "https://"), "http://")
	return minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(s.cfg.AccessKey, s.cfg.SecretKey, ""),
		Secure: s.cfg.UseSSL,
		Region: s.cfg.Region,
	})
}

func (s *s3Store) Ping(ctx context.Context) error {
	client, err := s.client()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	ok, err := client.BucketExists(ctx, s.cfg.Bucket)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("bucket %q 不存在", s.cfg.Bucket)
	}
	return nil
}

func (s *s3Store) Put(ctx context.Context, key string, r io.Reader, size int64, contentType string) error {
	client, err := s.client()
	if err != nil {
		return err
	}
	_, err = client.PutObject(ctx, s.cfg.Bucket, key, r, size, minio.PutObjectOptions{ContentType: contentType})
	return err
}

func (s *s3Store) Get(ctx context.Context, key string) (io.ReadCloser, error) {
	client, err := s.client()
	if err != nil {
		return nil, err
	}
	obj, err := client.GetObject(ctx, s.cfg.Bucket, key, minio.GetObjectOptions{})
	if err != nil {
		return nil, err
	}
	return obj, nil
}

func (s *s3Store) Delete(ctx context.Context, key string) error {
	client, err := s.client()
	if err != nil {
		return err
	}
	return client.RemoveObject(ctx, s.cfg.Bucket, key, minio.RemoveObjectOptions{})
}
