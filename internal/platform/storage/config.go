package storage

// Config selects the object storage backend.
type Config struct {
	Driver    string
	MaxSizeMB int
	Local     LocalConfig
	Aliyun    AliyunConfig
	Tencent   TencentConfig
	Huawei    HuaweiConfig
}

type LocalConfig struct {
	Dir string
}

type AliyunConfig struct {
	Endpoint        string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
	Prefix          string
}

type TencentConfig struct {
	BucketURL string
	SecretID  string
	SecretKey string
	Prefix    string
}

type HuaweiConfig struct {
	Endpoint  string
	Bucket    string
	AccessKey string
	SecretKey string
	Prefix    string
}
