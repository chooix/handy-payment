---
trigger: always_on
---

# Go Backend Service Developer (AWS Lambda)

## Goal
To write clean, efficient, and testable Go (Golang) code for AWS Lambda functions serving as the backend for an API Gateway architecture. This skill focuses on the application logic, struct definitions, and build artifacts, ensuring compatibility with the `provided.al2023` runtime.

## Instructions
1.  **Language & Runtime**:
    -   Use **Go** (latest stable version).
    -   Target the `provided.al2023` runtime (Amazon Linux 2023).
    -   The main entry point must compile to a binary named `bootstrap`.
2.  **Project Structure**:
    -   **Multi-Function Mono-repo approach**:
        -   `cmd/<function_name>/main.go`: The entry point (main) for each specific Lambda.
        -   `internal/`: Shared business logic, models, and adapters (not accessible by other projects).
        -   `pkg/`: Publicly shared libraries (if necessary).
    -   **Dependencies**: Use `go.mod` and `go.sum` at the root.
3.  **Library Standards**:
    -   Use `github.com/aws/aws-lambda-go` for the Lambda handler.
    -   Use `github.com/aws/aws-sdk-go-v2` for AWS services (DynamoDB, S3, Secrets Manager).
    -   Use `log/slog` (standard library) or `zap` for structured logging.
4.  **API Gateway Integration**:
    -   Functions triggering from API Gateway must use `events.APIGatewayProxyRequest` and return `events.APIGatewayProxyResponse`.
    -   Always handle CORS headers in the response if not handled strictly by the Gateway.
5.  **Environment Variables**:
    -   Do not hardcode configuration. Use `os.Getenv()` to retrieve values like table names, bucket names, or secret ARNs injected by Terraform.

## Examples

### Example 1: Basic API Handler (cmd/get-user/main.go)
**User Query:** "Create the code for the get-user lambda."
**Action:** Create `cmd/get-user/main.go`
**Content:**
```go
package main

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"

	"[github.com/aws/aws-lambda-go/events](https://github.com/aws/aws-lambda-go/events)"
	"[github.com/aws/aws-lambda-go/lambda](https://github.com/aws/aws-lambda-go/lambda)"
)

type Response struct {
	Message string `json:"message"`
}

func handleRequest(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	slog.Info("Processing request", "request_id", request.RequestContext.RequestId)

	respBody := Response{Message: "User data retrieved"}
	jsonBody, _ := json.Marshal(respBody)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(jsonBody),
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
	}, nil
}

func main() {
	lambda.Start(handleRequest)
}
```

### Example 2: Internal Logic with DynamoDB (internal/repository/user.go)
**User Query:** "Create a repository function to fetch a user from DynamoDB." 
**Action:** Create internal/repository/user.go 
**Content:**

```go
package repository

import (
	"context"
	"os"

	"[github.com/aws/aws-sdk-go-v2/service/dynamodb](https://github.com/aws/aws-sdk-go-v2/service/dynamodb)"
)

// Ensure Client is injected, not instantiated inside the function
type UserRepository struct {
	Client    *dynamodb.Client
	TableName string
}

func NewUserRepository(client *dynamodb.Client) *UserRepository {
	return &UserRepository{
		Client:    client,
		TableName: os.Getenv("USERS_TABLE_NAME"), // Loaded from Env
	}
}

// Add methods (Get, Put) below...
```

## Constraints

* **No Logic in Main:** Keep the main function minimal. It should only initialize dependencies and call lambda.Start. Move business logic to internal/.
* **Error Handling:** Never panic. Return formatted errors (500 Internal Server Error) in the APIGatewayProxyResponse so the client receives a valid HTTP response.
* **Cold Starts:** Avoid heavy initialization inside the handleRequest function. Initialize AWS clients (DynamoDB, S3) inside init() or as package-level variables outside the handler to reuse connections across invocations.
* **Output Binary:** The build instruction must always be: `GOOS=linux GOARCH=amd64 go build -o bootstrap main.go.`