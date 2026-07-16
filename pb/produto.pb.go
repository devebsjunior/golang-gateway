package pb

import (
	reflect "reflect"
	sync "sync"
	unsafe "unsafe"
	protoreflect "google.golang.org/protobuf/reflect/protoreflect"
	protoimpl "google.golang.org/protobuf/runtime/protoimpl"
)

const (
	// Verify that this generated code is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(20 - protoimpl.MinVersion)
	// Verify that runtime/protoimpl is sufficiently up-to-date.
	_ = protoimpl.EnforceVersion(protoimpl.MaxVersion - 20)
)

type Vazio struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *Vazio) Reset() {
	*x = Vazio{}
	mi := &file_proto_produto_proto_msgTypes[0]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *Vazio) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*Vazio) ProtoMessage() {}

func (x *Vazio) ProtoReflect() protoreflect.Message {
	mi := &file_proto_produto_proto_msgTypes[0]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use Vazio.ProtoReflect.Descriptor instead.
func (*Vazio) Descriptor() ([]byte, []int) {
	return file_proto_produto_proto_rawDescGZIP(), []int{0}
}

type CriarProdutoRequest struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Nome          string                 `protobuf:"bytes,1,opt,name=nome,proto3" json:"nome,omitempty"`
	Preco         float64                `protobuf:"fixed64,2,opt,name=preco,proto3" json:"preco,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *CriarProdutoRequest) Reset() {
	*x = CriarProdutoRequest{}
	mi := &file_proto_produto_proto_msgTypes[1]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *CriarProdutoRequest) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*CriarProdutoRequest) ProtoMessage() {}

func (x *CriarProdutoRequest) ProtoReflect() protoreflect.Message {
	mi := &file_proto_produto_proto_msgTypes[1]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use CriarProdutoRequest.ProtoReflect.Descriptor instead.
func (*CriarProdutoRequest) Descriptor() ([]byte, []int) {
	return file_proto_produto_proto_rawDescGZIP(), []int{1}
}

func (x *CriarProdutoRequest) GetNome() string {
	if x != nil {
		return x.Nome
	}
	return ""
}

func (x *CriarProdutoRequest) GetPreco() float64 {
	if x != nil {
		return x.Preco
	}
	return 0
}

type ProdutoResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Id            uint32                 `protobuf:"varint,1,opt,name=id,proto3" json:"id,omitempty"`
	Nome          string                 `protobuf:"bytes,2,opt,name=nome,proto3" json:"nome,omitempty"`
	Preco         float64                `protobuf:"fixed64,3,opt,name=preco,proto3" json:"preco,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ProdutoResponse) Reset() {
	*x = ProdutoResponse{}
	mi := &file_proto_produto_proto_msgTypes[2]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ProdutoResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ProdutoResponse) ProtoMessage() {}

func (x *ProdutoResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_produto_proto_msgTypes[2]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use ProdutoResponse.ProtoReflect.Descriptor instead.
func (*ProdutoResponse) Descriptor() ([]byte, []int) {
	return file_proto_produto_proto_rawDescGZIP(), []int{2}
}

func (x *ProdutoResponse) GetId() uint32 {
	if x != nil {
		return x.Id
	}
	return 0
}

func (x *ProdutoResponse) GetNome() string {
	if x != nil {
		return x.Nome
	}
	return ""
}

func (x *ProdutoResponse) GetPreco() float64 {
	if x != nil {
		return x.Preco
	}
	return 0
}

type ListaProdutosResponse struct {
	state         protoimpl.MessageState `protogen:"open.v1"`
	Produtos      []*ProdutoResponse     `protobuf:"bytes,1,rep,name=produtos,proto3" json:"produtos,omitempty"`
	unknownFields protoimpl.UnknownFields
	sizeCache     protoimpl.SizeCache
}

func (x *ListaProdutosResponse) Reset() {
	*x = ListaProdutosResponse{}
	mi := &file_proto_produto_proto_msgTypes[3]
	ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
	ms.StoreMessageInfo(mi)
}

func (x *ListaProdutosResponse) String() string {
	return protoimpl.X.MessageStringOf(x)
}

func (*ListaProdutosResponse) ProtoMessage() {}

func (x *ListaProdutosResponse) ProtoReflect() protoreflect.Message {
	mi := &file_proto_produto_proto_msgTypes[3]
	if x != nil {
		ms := protoimpl.X.MessageStateOf(protoimpl.Pointer(x))
		if ms.LoadMessageInfo() == nil {
			ms.StoreMessageInfo(mi)
		}
		return ms
	}
	return mi.MessageOf(x)
}

// Deprecated: Use ListaProdutosResponse.ProtoReflect.Descriptor instead.
func (*ListaProdutosResponse) Descriptor() ([]byte, []int) {
	return file_proto_produto_proto_rawDescGZIP(), []int{3}
}

func (x *ListaProdutosResponse) GetProdutos() []*ProdutoResponse {
	if x != nil {
		return x.Produtos
	}
	return nil
}

var File_proto_produto_proto protoreflect.FileDescriptor

const file_proto_produto_proto_rawDesc = "" +
	"\n" +
	"\x13proto/produto.proto\x12\aproduto\"\a\n" +
	"\x05Vazio\"?\n" +
	"\x13CriarProdutoRequest\x12\x12\n" +
	"\x04nome\x18\x01 \x01(\tR\x04nome\x12\x14\n" +
	"\x05preco\x18\x02 \x01(\x01R\x05preco\"K\n" +
	"\x0fProdutoResponse\x12\x0e\n" +
	"\x02id\x18\x01 \x01(\rR\x02id\x12\x12\n" +
	"\x04nome\x18\x02 \x01(\tR\x04nome\x12\x14\n" +
	"\x05preco\x18\x03 \x01(\x01R\x05preco\"M\n" +
	"\x15ListaProdutosResponse\x124\n" +
	"\bprodutos\x18\x01 \x03(\v2\x18.produto.ProdutoResponseR\bprodutos2\x9a\x01\n" +
	"\x0eProdutoService\x12F\n" +
	"\fCriarProduto\x12\x1c.produto.CriarProdutoRequest\x1a\x18.produto.ProdutoResponse\x12@\n" +
	"\x0eListarProdutos\x12\x0e.produto.Vazio\x1a\x1e.produto.ListaProdutosResponseB\x0fZ\rgo-gateway/pbb\x06proto3"

var (
	file_proto_produto_proto_rawDescOnce sync.Once
	file_proto_produto_proto_rawDescData []byte
)

func file_proto_produto_proto_rawDescGZIP() []byte {
	file_proto_produto_proto_rawDescOnce.Do(func() {
		file_proto_produto_proto_rawDescData = protoimpl.X.CompressGZIP(unsafe.Slice(unsafe.StringData(file_proto_produto_proto_rawDesc), len(file_proto_produto_proto_rawDesc)))
	})
	return file_proto_produto_proto_rawDescData
}

var file_proto_produto_proto_msgTypes = make([]protoimpl.MessageInfo, 4)
var file_proto_produto_proto_goTypes = []any{
	(*Vazio)(nil),                 // 0: produto.Vazio
	(*CriarProdutoRequest)(nil),   // 1: produto.CriarProdutoRequest
	(*ProdutoResponse)(nil),       // 2: produto.ProdutoResponse
	(*ListaProdutosResponse)(nil), // 3: produto.ListaProdutosResponse
}
var file_proto_produto_proto_depIdxs = []int32{
	2, // 0: produto.ListaProdutosResponse.produtos:type_name -> produto.ProdutoResponse
	1, // 1: produto.ProdutoService.CriarProduto:input_type -> produto.CriarProdutoRequest
	0, // 2: produto.ProdutoService.ListarProdutos:input_type -> produto.Vazio
	2, // 3: produto.ProdutoService.CriarProduto:output_type -> produto.ProdutoResponse
	3, // 4: produto.ProdutoService.ListarProdutos:output_type -> produto.ListaProdutosResponse
	3, // [3:5] is the sub-list for method output_type
	1, // [1:3] is the sub-list for method input_type
	1, // [1:1] is the sub-list for extension type_name
	1, // [1:1] is the sub-list for extension extendee
	0, // [0:1] is the sub-list for field type_name
}

func init() { file_proto_produto_proto_init() }
func file_proto_produto_proto_init() {
	if File_proto_produto_proto != nil {
		return
	}
	type x struct{}
	out := protoimpl.TypeBuilder{
		File: protoimpl.DescBuilder{
			GoPackagePath: reflect.TypeOf(x{}).PkgPath(),
			RawDescriptor: unsafe.Slice(unsafe.StringData(file_proto_produto_proto_rawDesc), len(file_proto_produto_proto_rawDesc)),
			NumEnums:      0,
			NumMessages:   4,
			NumExtensions: 0,
			NumServices:   1,
		},
		GoTypes:           file_proto_produto_proto_goTypes,
		DependencyIndexes: file_proto_produto_proto_depIdxs,
		MessageInfos:      file_proto_produto_proto_msgTypes,
	}.Build()
	File_proto_produto_proto = out.File
	file_proto_produto_proto_goTypes = nil
	file_proto_produto_proto_depIdxs = nil
}
