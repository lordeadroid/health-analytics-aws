package main

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"log"
	"os"
)

type DataRecord struct {
	Date  string  `json:"date"`
	Value float64 `json:"value"`
}

type DynamoDBClient struct {
	client     *dynamodb.Client
	table_name string
}

func NewDynamoDBClient(table_name string) (*DynamoDBClient, error) {
	cfg, err := config.LoadDefaultConfig(context.TODO())
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	client := dynamodb.NewFromConfig(cfg)

	return &DynamoDBClient{
		client:     client,
		table_name: table_name,
	}, nil
}

func (db *DynamoDBClient) GetRecords(ctx context.Context, limit int) ([]byte, error) {
	scanInput := &dynamodb.ScanInput{
		TableName: aws.String(db.table_name),
	}

	if limit > 0 {
		scanInput.Limit = aws.Int32(int32(limit))
	}

	result, err := db.client.Scan(ctx, scanInput)
	if err != nil {
		return nil, fmt.Errorf("failed to scan table: %v", err)
	}

	var records []DataRecord
	err = attributevalue.UnmarshalListOfMaps(result.Items, &records)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal DynamoDB item: %v", err)
	}

	data, err := json.Marshal(records)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal to JSON: %v", err)
	}

	return data, nil
}

func handler(request events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	table_name := os.Getenv("TABLE_NAME")
	if table_name == "" {
		return events.APIGatewayProxyResponse{
			Body:       `{"message": "TABLE_NAME env variable not set"}`,
			StatusCode: 500,
		}, fmt.Errorf("TABLE_NAME environment variable is required")
	}

	db, err := NewDynamoDBClient(table_name)
	if err != nil {
		log.Fatal("Failed to create DynamoDB client:", err)
	}

	ctx := context.Background()
	data, err := db.GetRecords(ctx, 0)

	if err != nil {
		return events.APIGatewayProxyResponse{Body: `{"message": "Error getting data"}`, StatusCode: 500}, err
	}

	return events.APIGatewayProxyResponse{Body: string(data), StatusCode: 200}, nil
}

func main() {
	lambda.Start(handler)
}
