# ---------- builder ----------
    FROM golang:1.22-alpine AS builder

    WORKDIR /src
    
    # Cache das deps.
    COPY go.mod go.sum ./
    RUN go mod download
    
    # Copia o resto do código.
    COPY . .
    
    # Compila estaticamente.
    RUN CGO_ENABLED=0 GOOS=linux go build \
        -ldflags="-s -w" \
        -o /out/api ./cmd/api
    
    # ---------- runtime ----------
    FROM gcr.io/distroless/base-debian12
    
    WORKDIR /app
    COPY --from=builder /out/api /app/api
    COPY migrations /app/migrations
    COPY keys /app/keys
    
    ENV HTTP_PORT=8080
    EXPOSE 8080
    
    USER nonroot:nonroot
    ENTRYPOINT ["/app/api"]