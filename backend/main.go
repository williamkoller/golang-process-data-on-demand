package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"sort"
	"strconv"

	"github.com/gin-gonic/gin"
)

type Produto struct {
	ID     int     `json:"id"`
	Nome   string  `json:"nome"`
	Preco  float64 `json:"preco"`
	Imagem string  `json:"imagem"`
}

var produtos []Produto

func carregarProdutos() error {
	file, err := os.Open("backend/produtos.json")
	if err != nil {
		return err
	}
	defer file.Close()

	err = json.NewDecoder(file).Decode(&produtos)
	if err != nil {
		return err
	}

	sort.Slice(produtos, func(i, j int) bool {
		return produtos[i].ID < produtos[j].ID
	})

	return nil
}

func produtosHandler(c *gin.Context) {
	offset, _ := strconv.Atoi(c.DefaultQuery("offset", "0"))
	limite, _ := strconv.Atoi(c.DefaultQuery("limite", "20"))

	if offset < 0 {
		offset = 0
	}
	if offset > len(produtos) {
		offset = len(produtos)
	}
	fim := offset + limite
	if fim > len(produtos) {
		fim = len(produtos)
	}

	c.JSON(http.StatusOK, gin.H{
		"produtos": produtos[offset:fim],
	})
}

func main() {
	if err := carregarProdutos(); err != nil {
		panic(fmt.Sprintf("Erro ao carregar produtos: %v", err))
	}

	r := gin.Default()
	r.StaticFile("/", "./frontend/index.html")
	r.GET("/produtos", produtosHandler)

	r.Run(":8080")
}
