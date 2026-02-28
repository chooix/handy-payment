package repository

import (
	"context"
	"strconv"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"

	"handy-payment/internal/domain"
)

const (
	TransactionStatusCreated   = "created"
	TransactionStatusPending   = "pending"
	TransactionStatusApproved  = "approved"
	TransactionStatusRejected  = "rejected"
	TransactionStatusCancelled = "cancelled"
)

type TransactionRepository struct {
	client *dynamodb.Client
}

func NewTransactionRepository(client *dynamodb.Client) *TransactionRepository {
	return &TransactionRepository{client: client}
}

func (r *TransactionRepository) SaveTransaction(ctx context.Context, transaction *domain.Transaction) error {
	r.client.PutItem(ctx, &dynamodb.PutItemInput{
		TableName: aws.String("transactions"),
		Item: map[string]types.AttributeValue{
			"id": &types.AttributeValueMemberS{
				Value: transaction.ID,
			},
			"title": &types.AttributeValueMemberS{
				Value: transaction.Title,
			},
			"quantity": &types.AttributeValueMemberN{
				Value: strconv.Itoa(transaction.Quantity),
			},
			"unitPrice": &types.AttributeValueMemberN{
				Value: strconv.FormatFloat(transaction.UnitPrice, 'f', 2, 64),
			},
			"status": &types.AttributeValueMemberS{
				Value: TransactionStatusCreated,
			},
		},
	})
	return nil
}
