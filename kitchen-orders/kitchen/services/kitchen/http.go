package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"time"

	"github.com/sharleen/kitchen/services/common/genproto/orders"
)

type httpServer struct {
	addr string
}

func NewHttpServer (addr string) *httpServer{
	return &httpServer{
		addr: addr,
	}
}

func (s *httpServer) Run() error {
	router := http.NewServeMux()

	conn := NewGRPCClient(":9000")
	defer conn.Close()

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		grpcClient := orders.NewOrderServiceClient(conn)

		ctx, cancel := context.WithTimeout(r.Context(), time.Second*10)
		defer cancel()

		log.Println("calling CreateOrder...")
		_, err := grpcClient.CreateOrder(ctx, &orders.CreateOrderRequest{
			CustomerID: 24,
			ProductID: 3123,
			Quantity: 2,
		})
		if err != nil {
			log.Fatalf("CreateOrder error: %v", err)
		}
		log.Println("CreateOrder succeeded")

		log.Println("calling GetOrders...")
		getOrdersResponse, err := grpcClient.GetOrders(ctx, &orders.GetOrdersRequest{CustomerID: 24})
		if err != nil {
			log.Fatalf("GetOrders error: %v", err)
		}
		log.Println("GetOrders succeeded")

		t := template.Must(template.New("orders").Parse(ordersTemplate))

		if err := t.Execute(w, getOrdersResponse.GetOrders()); err != nil {
			log.Fatalf("template error: %v", err)
		}
		
	})

	log.Println("Starting server on", s.addr)

	return http.ListenAndServe(s.addr, router)
}

var ordersTemplate = `
<!DOCTYPE html>
<html>
<head>
    <title>Kitchen Orders</title>
</head>
<body>
    <h1>Orders List</h1>
    <table border="1">
        <tr>
            <th>Order ID</th>
            <th>Customer ID</th>
            <th>Quantity</th>
        </tr>
        {{range .}}
        <tr>
            <td>{{.OrderID}}</td>
            <td>{{.CustomerID}}</td>
            <td>{{.Quantity}}</td>
        </tr>
        {{end}}
    </table>
</body>
</html>`