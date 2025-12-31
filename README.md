# Go Platform Kit

## Sobre

Esta é a **versão inicial** de uma biblioteca de componentes em Go, projetada para acelerar o desenvolvimento de APIs e plataformas web. O kit fornece componentes padronizados e reutilizáveis que seguem as melhores práticas da linguagem.

## Componentes Disponíveis

### API Response (`pkg/api`)

- **StandardResponse**: Estrutura padronizada para respostas HTTP
- **OK()**: Resposta de sucesso (200)
- **Created()**: Resposta de criação (201)
- **Problem()**: Resposta de erro personalizada
- **BadRequest()**: Erro 400 - Requisição inválida
- **Unauthorized()**: Erro 401 - Não autorizado
- **NotFound()**: Erro 404 - Recurso não encontrado
- **InternalError()**: Erro 500 - Erro interno do servidor

## Instalação

```bash
go get github.com/betobrandaojr/go-platform-kit
```

## Uso Básico

```go
import "github.com/betobrandaojr/go-platform-kit/pkg/api"

// Respostas de sucesso
api.OK(w, map[string]string{"message": "Hello World"})
api.Created(w, user)

// Respostas de erro
api.BadRequest(w, "Dados inválidos")
api.NotFound(w, "Usuário não encontrado")
api.Unauthorized(w, "Token inválido")
api.InternalError(w, "Erro interno")

// Erro personalizado
api.Problem(w, http.StatusTeapot, "Sou um bule")
```

## Status do Projeto

🚧 **Em desenvolvimento ativo** - Esta é a versão inicial da biblioteca

## Contribuição

Contribuições são bem-vindas! Sinta-se à vontade para abrir issues ou pull requests.
