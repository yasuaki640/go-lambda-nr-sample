package lambda

import (
	"context"
	"github.com/aws/aws-lambda-go/events"
	"testing"
)

func TestHandler(t *testing.T) {
	tests := []struct {
		name    string
		request events.APIGatewayProxyRequest
		want    events.APIGatewayProxyResponse
	}{
		{
			name: "正常なリクエスト",
			request: events.APIGatewayProxyRequest{
				Path:       "/",
				HTTPMethod: "GET",
			},
			want: events.APIGatewayProxyResponse{
				StatusCode: 200,
				Body:       "hello",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			response, err := handler(context.Background(), tt.request)

			if err != nil {
				t.Errorf("handler() error = %v, want nil", err)
			}

			if response.StatusCode != tt.want.StatusCode {
				t.Errorf("handler() StatusCode = %v, want %v", response.StatusCode, tt.want.StatusCode)
			}

			if response.Body != tt.want.Body {
				t.Errorf("handler() Body = %v, want %v", response.Body, tt.want.Body)
			}
		})
	}
}
