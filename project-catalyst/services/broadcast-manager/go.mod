module github.com/project-catalyst/services/broadcast-manager

go 1.22

require (
	github.com/project-catalyst/pkg v0.0.0
	github.com/segmentio/kafka-go v0.4.47
	go.mongodb.org/mongo-driver v1.13.1
)

replace github.com/project-catalyst/pkg => ../../pkg
