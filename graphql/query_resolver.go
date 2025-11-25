package main

type queryResolver struct {
	server *Server
}

// func (r *queryResolver) Account(ctx context.Context,pagination *PaginationInput, id string) ([]*Account, error) {
// 	return r.server.accountClient.GetAccounts(ctx,pagination, id)
// }

// func (r *queryResolver) Product(ctx context.Context,pagination *PaginationInput, id string) ([]*Product, error) {
// 	return r.server.catalogClient.GetProducts(ctx, pagination, id)
// }
