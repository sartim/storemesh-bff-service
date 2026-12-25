package main

import (
	"context"
	"strings"
	"testing"

	"github.com/graphql-go/graphql"
	"google.golang.org/grpc"
	orderv1 "storemesh-order-service/gen/storemesh/order/v1"
)

type cancelOrderClientStub struct {
	orderv1.OrderServiceClient
	response *orderv1.CancelOrderResponse
	err      error
	request  *orderv1.CancelOrderRequest
}

func (stub *cancelOrderClientStub) CancelOrder(_ context.Context, request *orderv1.CancelOrderRequest, _ ...grpc.CallOption) (*orderv1.CancelOrderResponse, error) {
	stub.request = request
	return stub.response, stub.err
}

func TestGraphQLCancelOrderReturnsOwnedOrder(t *testing.T) {
	orders := &cancelOrderClientStub{response: &orderv1.CancelOrderResponse{
		Order: &orderv1.Order{OrderId: "order-1", CustomerId: "customer-1"},
	}}
	s := &server{orders: orders}
	ctx := context.WithValue(context.Background(), graphQLServerKey{}, s)
	ctx = context.WithValue(ctx, graphQLCustomerKey{}, "customer-1")

	result := graphql.Do(graphql.Params{
		Schema:        productGraphQLSchema,
		RequestString: `mutation { cancelOrder(orderId: "order-1") { id customerId } }`,
		Context:       ctx,
	})
	if len(result.Errors) != 0 {
		t.Fatalf("cancellation returned errors: %v", result.Errors)
	}
	if orders.request == nil || orders.request.GetOrderId() != "order-1" {
		t.Fatalf("cancel request = %#v, want order-1", orders.request)
	}
	order := result.Data.(map[string]interface{})["cancelOrder"].(map[string]interface{})
	if order["id"] != "order-1" || order["customerId"] != "customer-1" {
		t.Fatalf("cancelled order = %#v", order)
	}
}

func TestGraphQLCancelOrderRejectsResponseOwnedByAnotherCustomer(t *testing.T) {
	orders := &cancelOrderClientStub{response: &orderv1.CancelOrderResponse{
		Order: &orderv1.Order{OrderId: "order-1", CustomerId: "customer-2"},
	}}
	s := &server{orders: orders}
	ctx := context.WithValue(context.Background(), graphQLServerKey{}, s)
	ctx = context.WithValue(ctx, graphQLCustomerKey{}, "customer-1")

	result := graphql.Do(graphql.Params{
		Schema:        productGraphQLSchema,
		RequestString: `mutation { cancelOrder(orderId: "order-1") { id customerId } }`,
		Context:       ctx,
	})
	if len(result.Errors) == 0 || !strings.Contains(result.Errors[0].Message, "not owned by the authenticated customer") {
		t.Fatalf("expected ownership error, got: %v", result.Errors)
	}
}
