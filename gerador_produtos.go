package main

import (
	"encoding/json"
	"fmt"
	"net/url"
	"os"
)

type Produto struct {
	ID     int     `json:"id"`
	Nome   string  `json:"nome"`
	Preco  float64 `json:"preco"`
	Imagem string  `json:"imagem"`
}

func main() {
	var produtos []Produto
	for i := 1; i <= 5000; i++ {
		nome := fmt.Sprintf("Produto %d", i)
		imagem := fmt.Sprintf("https://placehold.co/400x200?text=%s&font=roboto", url.QueryEscape(nome))
		produtos = append(produtos, Produto{
			ID:     i,
			Nome:   nome,
			Preco:  10.0 + float64(i)*0.02,
			Imagem: imagem,
		})
	}

	file, err := os.Create("backend/produtos.json")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	enc := json.NewEncoder(file)
	enc.SetIndent("", "  ")
	err = enc.Encode(produtos)
	if err != nil {
		panic(err)
	}

	fmt.Println("✅ Arquivo 'produtos.json' gerado com sucesso!")
}
