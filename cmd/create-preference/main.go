package main

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"log/slog"
	"net/http"
	"os"

	"handy-payment/internal/service"

	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

type Handler struct {
	svc      *service.PreferenceService
	DynamoDB *dynamodb.Client
}

func (h *Handler) HandleRequest(ctx context.Context, request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	slog.Info("Processing request", "request_id", request.RequestContext.RequestID)

	var reqBody service.PreferenceRequest
	if request.Body == "" {
		return clientError(http.StatusBadRequest, "Empty body")
	}

	// Simple check, usually API Gateway handles basic non-b64 JSON text
	// unless configured as binary.
	err := json.Unmarshal([]byte(request.Body), &reqBody)
	if err != nil {
		slog.Error("Failed to unmarshal body", "error", err)
		return clientError(http.StatusBadRequest, "Invalid JSON body")
	}

	resp, err := h.svc.CreatePreference(ctx, reqBody)
	if err != nil {
		slog.Error("Failed to create preference", "error", err)
		return serverError(err)
	}

	jsonBody, _ := json.Marshal(resp)

	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusOK,
		Body:       string(jsonBody),
		Headers: map[string]string{
			"Content-Type":                 "application/json",
			"Access-Control-Allow-Origin":  "*",
			"Access-Control-Allow-Methods": "POST, OPTIONS",
		},
	}, nil
}

func clientError(status int, msg string) (events.APIGatewayProxyResponse, error) {
	body := fmt.Sprintf(`{"error":"%s"}`, msg)
	return events.APIGatewayProxyResponse{
		StatusCode: status,
		Body:       body,
		Headers: map[string]string{
			"Content-Type":                "application/json",
			"Access-Control-Allow-Origin": "*",
		},
	}, nil
}

func serverError(err error) (events.APIGatewayProxyResponse, error) {
	return events.APIGatewayProxyResponse{
		StatusCode: http.StatusInternalServerError,
		Body:       fmt.Sprintf(`{"error":"Internal Server Error: %v"}`, err),
		Headers: map[string]string{
			"Content-Type":                "application/json",
			"Access-Control-Allow-Origin": "*",
		},
	}, nil
}

func main() {
	svc, err := service.NewPreferenceService()
	if err != nil {
		slog.Error("Failed to initialize service", "error", err)
		// We allow it to start even if broken config to avoid crash loops,
		// but requests will fail. Or we can exit.
		// For AWS Lambda, exiting init is usually better to signal failure.
		os.Exit(1)
	}
	cfg, err := config.LoadDefaultConfig(context.TODO(),
		config.WithRegion("us-west-2"),
	)
	if err != nil {
		log.Fatalf("unable to load SDK config, %v", err)
	}

	// Using the Config value, create the DynamoDB client
	DynamoDB := dynamodb.NewFromConfig(cfg)
	h := &Handler{svc: svc, DynamoDB: DynamoDB}
	lambda.Start(h.HandleRequest)
}
