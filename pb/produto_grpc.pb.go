package pb

import (
	context "context"
	grpc "google.golang.org/grpc"
	codes "google.golang.org/grpc/codes"
	status "google.golang.org/grpc/status"
)

 
const _ = grpc.SupportPackageIsVersion9

const (
	ProdutoService_CriarProduto_FullMethodName   = "/produto.ProdutoService/CriarProduto"
	ProdutoService_ListarProdutos_FullMethodName = "/produto.ProdutoService/ListarProdutos"
)

// ProdutoServiceClient is the client API for ProdutoService service.
//
// For semantics around ctx use and closing/ending streaming RPCs, please refer to https://pkg.go.dev/google.golang.org/grpc/?tab=doc#ClientConn.NewStream.
//
// O Serviço que o Quarkus vai rodar e o Go vai chamar
type ProdutoServiceClient interface {
	CriarProduto(ctx context.Context, in *CriarProdutoRequest, opts ...grpc.CallOption) (*ProdutoResponse, error)
	ListarProdutos(ctx context.Context, in *Vazio, opts ...grpc.CallOption) (*ListaProdutosResponse, error)
}

type produtoServiceClient struct {
	cc grpc.ClientConnInterface
}

func NewProdutoServiceClient(cc grpc.ClientConnInterface) ProdutoServiceClient {
	return &produtoServiceClient{cc}
}

func (c *produtoServiceClient) CriarProduto(ctx context.Context, in *CriarProdutoRequest, opts ...grpc.CallOption) (*ProdutoResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ProdutoResponse)
	err := c.cc.Invoke(ctx, ProdutoService_CriarProduto_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (c *produtoServiceClient) ListarProdutos(ctx context.Context, in *Vazio, opts ...grpc.CallOption) (*ListaProdutosResponse, error) {
	cOpts := append([]grpc.CallOption{grpc.StaticMethod()}, opts...)
	out := new(ListaProdutosResponse)
	err := c.cc.Invoke(ctx, ProdutoService_ListarProdutos_FullMethodName, in, out, cOpts...)
	if err != nil {
		return nil, err
	}
	return out, nil
}

// ProdutoServiceServer is the server API for ProdutoService service.
// All implementations must embed UnimplementedProdutoServiceServer
// for forward compatibility.
//
// O Serviço que o Quarkus vai rodar e o Go vai chamar
type ProdutoServiceServer interface {
	CriarProduto(context.Context, *CriarProdutoRequest) (*ProdutoResponse, error)
	ListarProdutos(context.Context, *Vazio) (*ListaProdutosResponse, error)
	mustEmbedUnimplementedProdutoServiceServer()
}

// UnimplementedProdutoServiceServer must be embedded to have
// forward compatible implementations.
//
// NOTE: this should be embedded by value instead of pointer to avoid a nil
// pointer dereference when methods are called.
type UnimplementedProdutoServiceServer struct{}

func (UnimplementedProdutoServiceServer) CriarProduto(context.Context, *CriarProdutoRequest) (*ProdutoResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method CriarProduto not implemented")
}
func (UnimplementedProdutoServiceServer) ListarProdutos(context.Context, *Vazio) (*ListaProdutosResponse, error) {
	return nil, status.Error(codes.Unimplemented, "method ListarProdutos not implemented")
}
func (UnimplementedProdutoServiceServer) mustEmbedUnimplementedProdutoServiceServer() {}
func (UnimplementedProdutoServiceServer) testEmbeddedByValue()                        {}

// UnsafeProdutoServiceServer may be embedded to opt out of forward compatibility for this service.
// Use of this interface is not recommended, as added methods to ProdutoServiceServer will
// result in compilation errors.
type UnsafeProdutoServiceServer interface {
	mustEmbedUnimplementedProdutoServiceServer()
}

func RegisterProdutoServiceServer(s grpc.ServiceRegistrar, srv ProdutoServiceServer) {
	// If the following call panics, it indicates UnimplementedProdutoServiceServer was
	// embedded by pointer and is nil.  This will cause panics if an
	// unimplemented method is ever invoked, so we test this at initialization
	// time to prevent it from happening at runtime later due to I/O.
	if t, ok := srv.(interface{ testEmbeddedByValue() }); ok {
		t.testEmbeddedByValue()
	}
	s.RegisterService(&ProdutoService_ServiceDesc, srv)
}

func _ProdutoService_CriarProduto_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(CriarProdutoRequest)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ProdutoServiceServer).CriarProduto(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ProdutoService_CriarProduto_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ProdutoServiceServer).CriarProduto(ctx, req.(*CriarProdutoRequest))
	}
	return interceptor(ctx, in, info, handler)
}

func _ProdutoService_ListarProdutos_Handler(srv interface{}, ctx context.Context, dec func(interface{}) error, interceptor grpc.UnaryServerInterceptor) (interface{}, error) {
	in := new(Vazio)
	if err := dec(in); err != nil {
		return nil, err
	}
	if interceptor == nil {
		return srv.(ProdutoServiceServer).ListarProdutos(ctx, in)
	}
	info := &grpc.UnaryServerInfo{
		Server:     srv,
		FullMethod: ProdutoService_ListarProdutos_FullMethodName,
	}
	handler := func(ctx context.Context, req interface{}) (interface{}, error) {
		return srv.(ProdutoServiceServer).ListarProdutos(ctx, req.(*Vazio))
	}
	return interceptor(ctx, in, info, handler)
}

// ProdutoService_ServiceDesc is the grpc.ServiceDesc for ProdutoService service.
// It's only intended for direct use with grpc.RegisterService,
// and not to be introspected or modified (even as a copy)
var ProdutoService_ServiceDesc = grpc.ServiceDesc{
	ServiceName: "produto.ProdutoService",
	HandlerType: (*ProdutoServiceServer)(nil),
	Methods: []grpc.MethodDesc{
		{
			MethodName: "CriarProduto",
			Handler:    _ProdutoService_CriarProduto_Handler,
		},
		{
			MethodName: "ListarProdutos",
			Handler:    _ProdutoService_ListarProdutos_Handler,
		},
	},
	Streams:  []grpc.StreamDesc{},
	Metadata: "proto/produto.proto",
}
