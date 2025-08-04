package lambda

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
)

func handler(ctx context.Context, event events.APIGatewayProxyRequest) (response events.APIGatewayProxyResponse, err error) {
	return events.APIGatewayProxyResponse{
		StatusCode: 200,
		Body:       "hello",
	}, nil
}
