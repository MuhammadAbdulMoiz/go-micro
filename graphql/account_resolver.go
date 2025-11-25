package main

type accountResolver struct {
	server *Server
}

// func (r *queryResolver) Account(ctx context.Context, id string) (*Account, error) {
// 	return r.server.accountClient.GetAccountByID(ctx, id)
// }

// func (r *accountResolver) Orders(ctx context.Context, obj *Account) ([]*Order, error) {
// 	return r.server.orderClient.GetOrders(ctx, obj.ID)
// }
