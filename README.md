# Desafio Back-end Stark Bank

Emite invoices Pix a cada 3h por 24h e, ao receber o webhook de pagamento,
transfere o valor líquido para a conta fixa do desafio.

## Rodando

1. `cp .env.example .env` e preencha `STARKBANK_PROJECT_ID`.
2. Gere as chaves ECDSA em `keys/` (ver `desafio-starkbank-go.md`).
3. `make docker-up`
4. Em outro terminal: `ngrok http 8080` e cadastre o webhook em
   `https://web.sandbox.starkbank.com/` → Integrações → Webhooks.

## Testes

```bash
make test
```

Para o passo a passo completo, veja **desafio-starkbank-go.md**.