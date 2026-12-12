package objectstore

import (
	"bytes"
	"context"
	"errors"
	"io"
	"io/fs"
	"testing"
)

func TestLocalStorePutGetDelete(t *testing.T) {
	store := &localStore{dir: t.TempDir()}
	ctx := context.Background()
	data := []byte("arsenal")
	if err := store.Put(ctx, "label-icons/1/a.txt", bytes.NewReader(data), int64(len(data)), "text/plain"); err != nil {
		t.Fatalf("Put: %v", err)
	}
	rc, err := store.Get(ctx, "label-icons/1/a.txt")
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil {
		t.Fatalf("ReadAll: %v", err)
	}
	if !bytes.Equal(got, data) {
		t.Fatalf("内容不一致: %q", got)
	}
	if err := store.Delete(ctx, "label-icons/1/a.txt"); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := store.Get(ctx, "label-icons/1/a.txt"); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("删除后 Get 应返回不存在, got %v", err)
	}
}

func TestLocalStoreSizeMismatch(t *testing.T) {
	store := &localStore{dir: t.TempDir()}
	data := []byte("abc")
	err := store.Put(context.Background(), "x.txt", bytes.NewReader(data), int64(len(data)+1), "text/plain")
	if err == nil {
		t.Fatal("大小不一致应返回错误")
	}
}
