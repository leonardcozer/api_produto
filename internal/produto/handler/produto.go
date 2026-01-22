package handler

import (
	"context"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/gorilla/mux"

	"api-go-arquitetura/internal/produto/dto"
	"api-go-arquitetura/internal/errors"
	"api-go-arquitetura/internal/produto/service"
	"api-go-arquitetura/internal/utils"
	"api-go-arquitetura/internal/validator"
)

// ProdutoHandler gerencia os handlers de produto
type ProdutoHandler struct {
	service service.ProdutoService
}

// NewProdutoHandler cria uma nova instância do ProdutoHandler
func NewProdutoHandler(svc service.ProdutoService) *ProdutoHandler {
	return &ProdutoHandler{
		service: svc,
	}
}

// ...existing code...
