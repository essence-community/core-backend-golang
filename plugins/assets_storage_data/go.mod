module data/assets_storage

go 1.24.2

replace share => ../../share

require (
	github.com/minio/minio-go/v7 v7.0.84
	go.uber.org/zap v1.27.1
	share v0.0.0-00010101000000-000000000000
)
