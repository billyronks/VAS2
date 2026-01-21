module github.com/project-catalyst/services/retry-manager

go 1.22

require (
	github.com/project-catalyst/pkg v0.0.0
	github.com/redis/go-redis/v9 v9.4.0
	github.com/segmentio/kafka-go v0.4.47
)

replace github.com/project-catalyst/pkg => ../../pkg
