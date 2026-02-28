## build

```bash
GOOS=linux GOARCH=amd64 go build -o ../infra-terraform/builds/transaction/bootstrap ./cmd/create-preference/main.go && zip -j ../infra-terraform/builds/transaction/transaction.zip ../infra-terraform/builds/transaction/bootstrap
```

