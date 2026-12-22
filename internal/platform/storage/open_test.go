package storage

import "testing"

func TestOpenRejectsUnknownDriver(t *testing.T) {
	if _, err := Open(Config{Driver: "unknown"}); err == nil {
		t.Fatal("expected unsupported driver")
	}
}

func TestOpenLocalRequiresDir(t *testing.T) {
	if _, err := Open(Config{Driver: DriverLocal}); err == nil {
		t.Fatal("expected missing local dir")
	}
}

func TestOpenCloudRequiresCredentials(t *testing.T) {
	if _, err := Open(Config{Driver: DriverAliyun}); err == nil {
		t.Fatal("expected aliyun config error")
	}
	if _, err := Open(Config{Driver: DriverTencent}); err == nil {
		t.Fatal("expected tencent config error")
	}
	if _, err := Open(Config{Driver: DriverHuawei}); err == nil {
		t.Fatal("expected huawei config error")
	}
}
