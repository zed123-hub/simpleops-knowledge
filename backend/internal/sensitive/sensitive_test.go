package sensitive

import (
	"strings"
	"testing"
)

func TestDetectSensitive(t *testing.T) {
	content := strings.Join([]string{
		"普通的一行",
		"password: hunter2hunter2",
		"连接串 postgres://app:S3cret@db:5432/app",
		"key AKIAIOSFODNN7EXAMPLE",
		"password: <your-password>", // 占位符不算
	}, "\n")
	findings, masked := DetectSensitive(content)
	if len(findings) != 3 {
		t.Fatalf("应该发现 3 处敏感信息，实际 %+v", findings)
	}
	for _, secret := range []string{"hunter2hunter2", "S3cret", "AKIAIOSFODNN7EXAMPLE"} {
		if strings.Contains(masked, secret) {
			t.Errorf("打码后不应该还有 %q：%s", secret, masked)
		}
		for _, f := range findings {
			if strings.Contains(f.Preview, secret) {
				t.Errorf("预览里不应该有原文 %q", secret)
			}
		}
	}
	if !strings.Contains(masked, "<your-password>") {
		t.Error("占位符不应该被打码")
	}
}
