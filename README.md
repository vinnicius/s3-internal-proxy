# S3 Internal Proxy

Um proxy Golang que redireciona requisições HTTP para um object store compatível com Thanos, usando configuração em formato YAML.

## Características

- ✅ Recebe requisições no endpoint `/<namespace>/...`
- ✅ Suporta configuração no formato do Thanos objstore
- ✅ Redireciona requisições para o object store (S3, GCS, Azure, etc)
- ✅ Usa `<namespace>` como prefixo na pasta de gravação
- ✅ Suporta operações GET, PUT, DELETE e HEAD

## Requisitos

- Go 1.21+
- Arquivo de configuração do Thanos objstore em YAML

## Instalação

```bash
go mod download
go build -o s3-internal-proxy
```

## Uso

```bash
./s3-internal-proxy --listen=:8080 --config=objstore-config.yaml
```

### Flags

- `--listen` (padrão: `:8080`): Endereço e porta para escuta
- `--config` (obrigatório): Caminho para o arquivo de configuração do Thanos objstore

## Exemplo de Configuração

### S3

```yaml
type: S3
config:
  bucket: my-bucket
  endpoint: s3.amazonaws.com
  access_key: <access-key>
  secret_key: <secret-key>
  insecure: false
  signature_version2: false
  encrypt_sse: false
```

### GCS

```yaml
type: GCS
config:
  bucket: my-bucket
  service_account: /path/to/sa.json
```

## Exemplos de Uso

### GET - Recuperar um objeto

```bash
curl -X GET http://localhost:8080/meu-namespace/path/to/object
```

### PUT - Fazer upload de um arquivo

```bash
curl -X PUT --data-binary @arquivo.txt http://localhost:8080/meu-namespace/path/to/object
```

### DELETE - Deletar um objeto

```bash
curl -X DELETE http://localhost:8080/meu-namespace/path/to/object
```

### HEAD - Verificar se um objeto existe

```bash
curl -I http://localhost:8080/meu-namespace/path/to/object
```

## Estrutura

- `main.go`: Servidor HTTP e configuração
- `handler.go`: Lógica de roteamento e proxy para o object store
- `go.mod`: Dependências do projeto

## Dependências

- `github.com/thanos-io/objstore`: Suporte a múltiplos object stores
- `gopkg.in/yaml.v3`: Parsing de YAML

## Namespace

Cada requisição deve incluir um namespace na URL. O namespace será usado como prefixo na pasta de gravação do object store:

```
GET /meu-namespace/arquivo.txt
   ↓
   Busca em: s3://bucket/meu-namespace/arquivo.txt
```

## Licença

MIT
