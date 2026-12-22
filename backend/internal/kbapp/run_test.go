package kbapp

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/zed123-hub/simpleops-knowledge/internal/jobs"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage"
	"github.com/zed123-hub/simpleops-knowledge/internal/storage/storagetest"
)

// 停服务时，正在执行的后台任务（建索引、同步 Git……）先收好尾，再关数据库：
// 以前不等就关，收尾写不进库，同步记录会一直停在“同步中”。
func TestStopWaitsForBackgroundJobs(t *testing.T) {
	url := storagetest.EmptySchemaURL(t)
	dir := t.TempDir()
	path := filepath.Join(dir, "config.yaml")
	conf := fmt.Sprintf("data_dir: %q\nserver:\n  listen: 127.0.0.1:0\ndatabase:\n  url: %q\ninventory:\n  path: %q\n",
		dir, url, filepath.Join(dir, "libraries.json"))
	if err := os.WriteFile(path, []byte(conf), 0o600); err != nil {
		t.Fatal(err)
	}
	ctx, stop := context.WithCancel(context.Background())
	defer stop()
	a, err := New(ctx, path)
	if err != nil {
		t.Fatal(err)
	}

	// 换成一个收到停止后还要 300 毫秒才写完库的任务。
	db, queue := a.db.Gorm, jobs.NewPGQueue(a.db.Gorm)
	started := make(chan struct{})
	var writeErr error
	finished := false
	a.kbWorker = &jobs.Worker{Name: "慢收尾", Queue: queue, Poll: 20 * time.Millisecond, Handlers: map[string]jobs.Handler{
		"test.slow": func(ctx context.Context, _ *jobs.Job) error {
			close(started)
			<-ctx.Done()
			time.Sleep(300 * time.Millisecond)
			writeErr = db.WithContext(context.WithoutCancel(ctx)).
				Exec(`INSERT INTO jobs (kind, payload, dedupe_key, max_attempts) VALUES ('test.finished', '{}', '', 1)`).Error
			finished = true
			return nil
		},
	}}
	if err := queue.Enqueue(ctx, "test.slow", nil); err != nil {
		t.Fatal(err)
	}

	done := make(chan error, 1)
	go func() { done <- a.Run(ctx) }()
	select {
	case <-started:
	case <-time.After(10 * time.Second):
		t.Fatal("任务没有开始执行")
	}
	stop()
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("正常停止不该报错：%v", err)
		}
	case <-time.After(20 * time.Second):
		t.Fatal("服务没有停下来")
	}
	if !finished || writeErr != nil {
		t.Fatalf("Run 返回时任务应已收尾、写进了库：收尾=%v，写库=%v", finished, writeErr)
	}
	check, err := storage.Open(context.Background(), url, storage.Options{MaxOpenConns: 1})
	if err != nil {
		t.Fatal(err)
	}
	defer check.Close()
	var n int64
	check.Gorm.Raw(`SELECT count(*) FROM jobs WHERE kind = 'test.finished'`).Scan(&n)
	if n != 1 {
		t.Fatalf("库里应有收尾时写的那一行，实际 %d 行", n)
	}
}
