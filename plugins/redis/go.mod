module provider/redis

go 1.24.2

replace share => ../../share

require (
	github.com/redis/go-redis/v9 v9.7.3
	share v0.0.0-00010101000000-000000000000
)
