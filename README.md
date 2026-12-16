# Clima por CEP no Google Cloud Run

Sistema em Go com deploy no Cloud Run — Go Expert

URL de acesso: https://full-cycle-go-expert-cloud-run-hevbkh5sca-rj.a.run.app/api/v1/weather/12345678

---

# Objetivo

Desenvolver um sistema em Go que receba um CEP, identifique a cidade correspondente e retorne o clima atual (temperatura em graus Celsius, Fahrenheit e Kelvin). O requisito final é que este sistema esteja publicado e acessível no Google Cloud Run.

---

# Requisitos funcionais

- Entrada: O sistema deve receber um CEP válido de 8 dígitos.
- Identificação de localização: O sistema deve realizar a busca do CEP para encontrar o nome da localização (cidade).
- Consulta de clima: A partir da localização, o sistema deve consultar a temperatura atual.
- Conversão: O sistema deve retornar as temperaturas formatadas em Celsius, Fahrenheit e Kelvin.

---

# Especificações da API (contrato)

Cenário 1: Sucesso — 200 OK

```json
{
  "temp_C": 28.5,
  "temp_F": 83.3,
  "temp_K": 301.65
}
```

Cenários de falha

| Cenário            | Condição                                                  | Status | Mensagem              |
|--------------------|-----------------------------------------------------------|--------|-----------------------|
| Formato inválido   | CEP sem 8 dígitos ou com caracteres inválidos             | 422    | Invalid postal code   |
| CEP não encontrado | CEP com formato correto, mas inexistente na base de dados | 404    | Postal code not found |

---

# Fórmulas de conversão

- Celsius para Fahrenheit: F = C × 1.8 + 32
- Celsius para Kelvin: K = C + 273

# Executando o projeto

Configure as variáveis de ambiente. O arquivo `cmd/api/.env.example` pode ser utilizado como referência, apenas a variável `WEATHER_API_KEY` não é fornecida, substitua com a sua chave.

```sh
cp cmd/api/.env.example cmd/api/.env
```

O projeto pode então ser executado com Docker Compose:

```sh
docker compose up
```

# Testes automatizados

Os testes podem ser executados com:

```sh
go test -v ./...
```
