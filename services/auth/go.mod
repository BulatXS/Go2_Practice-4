module singularity.com/pr4/services/auth

go 1.25.1

require (
	github.com/sirupsen/logrus v1.9.4
	google.golang.org/grpc v1.79.3
	singularity.com/pr4/proto v0.0.0-00010101000000-000000000000
	singularity.com/pr4/shared v0.0.0-00010101000000-000000000000
)

require (
	github.com/google/uuid v1.6.0 // indirect
	golang.org/x/net v0.48.0 // indirect
	golang.org/x/sys v0.39.0 // indirect
	golang.org/x/text v0.32.0 // indirect
	google.golang.org/genproto/googleapis/rpc v0.0.0-20251202230838-ff82c1b0f217 // indirect
	google.golang.org/protobuf v1.36.11 // indirect
)

replace singularity.com/pr4/shared => ../../shared

replace singularity.com/pr4/proto => ../../proto
