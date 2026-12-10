package objectstore

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"

	"gitee.com/eastsirius/alchemist-arsenal/internal/config"
)

// Store 是对象存储抽象。v1 仅用于初始化校验，后续模块复用。
type Store interface {
	Name() string
	Ping(ctx context.Context) error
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
