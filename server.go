package main

import (
	"context"

	pb "github.com/azpz30/grpc-protobufs/coffeeshop_proto"
)

type server struct {
	pb.UnimplementedCoffeeShopServer
}

func (s *server) GetMenu(menuRequest *pb.MenuRequest, srv pb.CoffeeShop_GetMenuServer) error {
	items := []*pb.Item{
		{
			Id:   "1",
			Name: "Black Coffee",
		},
		{
			Id:   "2",
			Name: "Americano",
		},
		{
			Id:   "3",
			Name: "Chai Latte",
		},
	}

	for idx, _ := range items {
		srv.Send(&pb.Menu{
			Items: items[0 : idx+1],
		})
	}
	return nil
}
func (s *server) PlaceOrder(ctx context.Context, order *pb.Order) (*pb.Receipt, error) {
	return &pb.Receipt{Id: "AB1234"}, nil
}
func (s *server) GetOrderStatus(ctx context.Context, receipt *pb.Receipt) (*pb.OrderStatus, error) {
	return &pb.OrderStatus{OrderID: "AB1234", Status: "in-progress"}, nil
}
