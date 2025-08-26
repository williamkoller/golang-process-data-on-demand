# 🛍️ Golang Process Data On Demand

Sistema de loja virtual com scroll infinito e processamento de dados sob demanda implementado em Go.

## 📋 Visão Geral

Este projeto demonstra um sistema de e-commerce com carregamento eficiente de dados através de scroll infinito bidirecional. O sistema é capaz de processar grandes volumes de dados (5.000 produtos) de forma otimizada, carregando apenas os dados necessários conforme a navegação do usuário.

## 🏗️ Arquitetura

### Estrutura do Projeto

```
golang-process-data-on-demand/
├── backend/
│   ├── main.go          # Servidor HTTP principal
│   └── produtos.json    # Base de dados dos produtos
├── frontend/
│   └── index.html       # Interface web com scroll infinito
├── gerador_produtos.go  # Script para gerar dados de teste
├── go.mod               # Dependências do Go
└── go.sum              # Checksum das dependências
```

### Componentes Principais

1. **Backend (Go + Gin)**

   - API RESTful para servir produtos
   - Paginação otimizada
   - Servidor de arquivos estáticos

2. **Frontend (HTML + JavaScript + TailwindCSS)**

   - Interface responsiva
   - Scroll infinito bidirecional
   - Prevenção de duplicação de dados

3. **Gerador de Dados**
   - Script para criar dados de teste
   - Geração de 5.000 produtos sintéticos

## 🚀 Funcionalidades

- ✅ **Scroll Infinito Bidirecional**: Carrega dados tanto ao rolar para baixo quanto para cima
- ✅ **Paginação Eficiente**: Carrega apenas 20 produtos por vez
- ✅ **Interface Responsiva**: Design adaptável para diferentes dispositivos
- ✅ **Prevenção de Duplicatas**: Sistema inteligente que evita carregar produtos já exibidos
- ✅ **Performance Otimizada**: Processamento sob demanda para grandes volumes de dados
- ✅ **Visual Moderno**: Interface clean com TailwindCSS

## 🛠️ Tecnologias Utilizadas

### Backend

- **Go 1.24.5**: Linguagem principal
- **Gin**: Framework web minimalista e performático
- **JSON**: Formato de dados para API e persistência

### Frontend

- **HTML5**: Estrutura da página
- **JavaScript ES6+**: Lógica do scroll infinito
- **TailwindCSS**: Framework CSS utilitário
- **Fetch API**: Comunicação com o backend

### Dependências Go

- `github.com/gin-gonic/gin v1.10.1`: Framework web

## 📦 Instalação e Configuração

### Pré-requisitos

- Go 1.24+ instalado
- Conexão com internet (para TailwindCSS CDN)

### Passo a Passo

1. **Clone o repositório**

```bash
git clone https://github.com/williamkoller/golang-process-data-on-demand.git
cd golang-process-data-on-demand
```

2. **Instale as dependências**

```bash
go mod download
```

3. **Gere os dados de teste**

```bash
go run gerador_produtos.go
```

4. **Execute o servidor**

```bash
cd backend
go run main.go
```

5. **Acesse a aplicação**

```
http://localhost:8080
```

## 🔧 Uso da API

### Endpoint Principal

**GET `/produtos`**

Retorna uma lista paginada de produtos.

#### Parâmetros de Query

- `offset` (int, opcional): Posição inicial (padrão: 0)
- `limite` (int, opcional): Quantidade de produtos (padrão: 20)

#### Exemplo de Requisição

```bash
curl "http://localhost:8080/produtos?offset=0&limite=20"
```

#### Exemplo de Resposta

```json
{
  "produtos": [
    {
      "id": 1,
      "nome": "Produto 1",
      "preco": 10.02,
      "imagem": "https://placehold.co/400x200?text=Produto+1&font=roboto"
    }
  ]
}
```

## 🎯 Como Funciona o Scroll Infinito

### Mecânica Principal

1. **Carga Inicial**: Carrega os primeiros 20 produtos
2. **Detecção de Scroll**: Monitora a posição do scroll
3. **Carregamento Dinâmico**:
   - **Para baixo**: Quando o usuário está próximo ao final da página
   - **Para cima**: Quando o usuário está próximo ao topo da página
4. **Prevenção de Duplicatas**: Verifica IDs existentes antes de adicionar novos produtos
5. **Reordenação**: Mantém os produtos ordenados por ID crescente

### Estados de Controle

- `carregando`: Previne múltiplas requisições simultâneas
- `fimInferior`: Indica que não há mais produtos para carregar abaixo
- `fimSuperior`: Indica que não há mais produtos para carregar acima

## 🔍 Estrutura de Dados

### Produto

```go
type Produto struct {
    ID     int     `json:"id"`
    Nome   string  `json:"nome"`
    Preco  float64 `json:"preco"`
    Imagem string  `json:"imagem"`
}
```

## ⚡ Performance

### Otimizações Implementadas

1. **Paginação Eficiente**: Carrega apenas dados necessários
2. **Cache no Frontend**: Evita re-renderização de produtos existentes
3. **Debounce de Scroll**: Previne múltiplas requisições desnecessárias
4. **Ordenação em Memória**: Mantém produtos ordenados sem reprocessamento

### Métricas Esperadas

- **Tempo de Resposta**: < 50ms por requisição
- **Uso de Memória**: Escalável com o volume de dados
- **Largura de Banda**: Otimizada por paginação

## 🧪 Testando a Aplicação

### Testes Manuais

1. **Scroll para Baixo**: Verifique se novos produtos são carregados
2. **Scroll para Cima**: Verifique se produtos anteriores são carregados
3. **Performance**: Teste com grandes volumes de dados
4. **Responsividade**: Teste em diferentes tamanhos de tela

### Cenários de Teste

- Navegação rápida entre produtos
- Scroll contínuo até os limites dos dados
- Reload da página em diferentes posições
- Teste de conectividade intermitente

## 📚 Conceitos Demonstrados

### Backend

- **API RESTful**: Design de endpoints limpos e eficientes
- **Paginação**: Implementação de offset e limite
- **Servir Arquivos Estáticos**: Configuração do Gin para frontend
- **Tratamento de Erros**: Validação de parâmetros e estados

### Frontend

- **Scroll Events**: Detecção de posição e direção do scroll
- **Async/Await**: Programação assíncrona moderna
- **DOM Manipulation**: Adição e reordenação dinâmica de elementos
- **State Management**: Controle de estados de carregamento

### Arquitetura

- **Separação de Responsabilidades**: Backend/Frontend bem definidos
- **Escalabilidade**: Design preparado para grandes volumes
- **User Experience**: Carregamento suave e intuitivo

## 🤝 Contribuindo

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📄 Licença

Este projeto é open source e está disponível sob a licença MIT.

## 👨‍💻 Autor

**William Koller** - [@williamkoller](https://github.com/williamkoller)

---

**Nota**: Este projeto foi desenvolvido para demonstrar conceitos de processamento de dados sob demanda e otimização de performance em aplicações web.
