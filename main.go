package main

import (
	"context"
	"go-gateway/middleware"
	"go-gateway/pb"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

func main() {
	// 1. Conecta ao microsserviço Java Quarkus de forma extremamente rápida via gRPC (Porta 9001)
	conn, err := grpc.NewClient("localhost:9001", grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("Erro ao conectar no microsserviço Quarkus: %v", err)
	}
	defer conn.Close()

	// 2. Instancia o cliente gRPC baseado no nosso contrato .proto
	client := pb.NewProdutoServiceClient(conn)

	// 3. Configura o Servidor Web HTTP (Gin)
	r := gin.Default()

	// Rota pública para checar se o Gateway está de pé
	r.GET("/status", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Go Gateway operacional!"})
	})

	// 4. Grupo de rotas protegidas por autenticação
	api := r.Group("/api")
	api.Use(middleware.AuthRequired()) // Protege todas as rotas deste bloco (precisa do Token Bearer)
	{
		// GET /api/produtos -> Busca a lista que está lá no Quarkus
		api.GET("/produtos", func(c *gin.Context) {
			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			resposta, err := client.ListarProdutos(ctx, &pb.Vazio{})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"erro": "O backend em Quarkus não respondeu ou deu erro."})
				return
			}

			c.JSON(http.StatusOK, resposta.Produtos)
		})

		// POST /api/produtos -> Envia dados de um novo produto para o Quarkus salvar
		api.POST("/produtos", func(c *gin.Context) {
			var body struct {
				Nome  string  `json:"nome" binding:"required"`
				Preco float64 `json:"preco" binding:"required"`
			}

			if err := c.ShouldBindJSON(&body); err != nil {
				c.JSON(http.StatusBadRequest, gin.H{"erro": "JSON inválido: " + err.Error()})
				return
			}

			ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
			defer cancel()

			// Faz o disparo binário via gRPC para o Quarkus persistir no Postgres
			novoProduto, err := client.CriarProduto(ctx, &pb.CriarProdutoRequest{
				Nome:  body.Nome,
				Preco: body.Preco,
			})
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"erro": "Não foi possível registrar o produto no backend."})
				return
			}

			c.JSON(http.StatusCreated, novoProduto)
		})
	}

	// 5. Roda o Gateway na porta pública padrão
	r.Run(":8080")
}
