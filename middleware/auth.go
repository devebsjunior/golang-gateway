package middleware

import (
	"net/http"
	"strings"
	"github.com/gin-gonic/gin"
)

// AuthRequired é o filtro que valida a presença do Token JWT nas rotas protegidas
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		// Verifica se o cabeçalho Authorization existe e começa com "Bearer "
		if authHeader == "" || !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{"erro": "Acesso negado. Token ausente ou inválido."})
			c.Abort() // Para a requisição aqui mesmo
			return
		}

		// Fluxo aprovado, segue para os endpoints gRPC
		c.Next()
	}
}
