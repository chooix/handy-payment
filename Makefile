

build:
	GOOS=linux GOARCH=arm64 CGO_ENABLED=0 go build -o ../infra-terraform/builds/transaction/bootstrap ./cmd/create-preference/main.go
