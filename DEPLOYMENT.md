# Guia de Deployment

## Deployment Local

### Requisitos

- Go 1.21+
- Arquivo de configuração do Thanos objstore em YAML

### Passos

1. **Clonar/Preparar o repositório**
   ```bash
   cd /Users/vinni/Codigos/s3-internal-proxy
   ```

2. **Copiar configuração**
   ```bash
   cp objstore-config.example.yaml objstore-config.yaml
   # Editar objstore-config.yaml com suas credenciais
   ```

3. **Build e execução**
   ```bash
   make deps   # Baixar dependências
   make build  # Compilar
   make run    # Executar
   ```

O servidor estará disponível em `http://localhost:8080`

## Deployment com Docker

### Build da Imagem

```bash
docker build -t s3-internal-proxy:latest .
```

### Execução do Container

```bash
docker run -d \
  --name s3-proxy \
  -p 8080:8080 \
  -v $(pwd)/objstore-config.yaml:/etc/s3-proxy/config.yaml \
  s3-internal-proxy:latest
```

## Deployment em Kubernetes

### ConfigMap para a configuração

```yaml
apiVersion: v1
kind: ConfigMap
metadata:
  name: s3-proxy-config
  namespace: default
data:
  config.yaml: |
    type: S3
    config:
      bucket: my-bucket
      endpoint: s3.amazonaws.com
      access_key: YOUR_ACCESS_KEY
      secret_key: YOUR_SECRET_KEY
      insecure: false
```

### Deployment

```yaml
apiVersion: apps/v1
kind: Deployment
metadata:
  name: s3-internal-proxy
  namespace: default
spec:
  replicas: 3
  selector:
    matchLabels:
      app: s3-internal-proxy
  template:
    metadata:
      labels:
        app: s3-internal-proxy
    spec:
      containers:
      - name: proxy
        image: s3-internal-proxy:latest
        ports:
        - containerPort: 8080
          name: http
        args:
          - --listen=:8080
          - --config=/etc/s3-proxy/config.yaml
        volumeMounts:
        - name: config
          mountPath: /etc/s3-proxy
        resources:
          requests:
            memory: "64Mi"
            cpu: "100m"
          limits:
            memory: "256Mi"
            cpu: "500m"
        livenessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 10
          periodSeconds: 10
        readinessProbe:
          httpGet:
            path: /health
            port: 8080
          initialDelaySeconds: 5
          periodSeconds: 5
      volumes:
      - name: config
        configMap:
          name: s3-proxy-config
---
apiVersion: v1
kind: Service
metadata:
  name: s3-internal-proxy
  namespace: default
spec:
  selector:
    app: s3-internal-proxy
  ports:
  - port: 8080
    targetPort: 8080
    name: http
  type: ClusterIP
```

## Variáveis de Ambiente

Você pode usar variáveis de ambiente na configuração do Thanos:

```yaml
type: S3
config:
  bucket: ${S3_BUCKET}
  endpoint: ${S3_ENDPOINT}
  access_key: ${S3_ACCESS_KEY}
  secret_key: ${S3_SECRET_KEY}
```

### Exemplo com Docker

```bash
docker run -d \
  --name s3-proxy \
  -p 8080:8080 \
  -e S3_BUCKET=my-bucket \
  -e S3_ENDPOINT=s3.amazonaws.com \
  -e S3_ACCESS_KEY=<key> \
  -e S3_SECRET_KEY=<secret> \
  -v $(pwd)/objstore-config.yaml:/etc/s3-proxy/config.yaml \
  s3-internal-proxy:latest
```

## Health Check

### Adicionar endpoint de health check

Para adicionar verificação de saúde, é recomendado adicionar um endpoint `/health`:

```go
http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    w.WriteHeader(http.StatusOK)
    fmt.Fprintf(w, "OK")
})
```

## Monitoramento

### Métricas Prometheus

A biblioteca `thanos-io/objstore` fornece métricas Prometheus. Para expor, adicione:

```go
import (
    "github.com/prometheus/client_golang/prometheus/promhttp"
)

http.Handle("/metrics", promhttp.Handler())
```

## Troubleshooting

### Erro ao conectar ao S3

```
failed to create bucket: access denied
```

- Verificar credenciais S3
- Verificar permissões da chave de acesso
- Verificar endpoint correto

### Erro de parsing de YAML

```
failed to parse YAML config
```

- Verificar sintaxe do arquivo YAML
- Verificar indentação
- Usar validador YAML online

### Timeout em requisições

- Aumentar `ReadTimeout` e `WriteTimeout` em `main.go`
- Verificar conectividade de rede com S3

## Performance

### Tuning

1. **Aumentar timeouts** se estiver recebendo muitos timeouts
2. **Aumentar pool de conexões** no objeto HTTP client
3. **Considerar cache** para leituras frequentes
4. **Usar load balancing** para múltiplas réplicas

### Limites Recomendados

- Máximo 3-5 réplicas por cluster
- Cache de conexões: 100
- Read/Write timeout: 30s
