module github.com/catalyst/vas/services/sdp-core

go 1.21

require (
	github.com/golang-jwt/jwt/v5 v5.0.0
	github.com/google/uuid v1.3.1
	github.com/project-catalyst/pkg v0.0.0
	go.mongodb.org/mongo-driver v1.12.1
	google.golang.org/grpc v1.58.2
	google.golang.org/protobuf v1.31.0
)

replace github.com/project-catalyst/pkg => ../../pkg
