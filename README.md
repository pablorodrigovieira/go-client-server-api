# Go Challenge - Client & Server

## Cotação do Dólar

Este projeto consiste em dois programas em Go: um **servidor (`server.go`)** e um **cliente (`client.go`)** para consultar e registrar a cotação do dólar (USD/BRL) usando uma API externa e SQLite.

---

## Funcionalidades

### Servidor (`server.go`)

- Roda um servidor HTTP na porta **8080**
- Endpoint: `/cotacao`
- Consome a API externa: [AwesomeAPI USD-BRL](https://economia.awesomeapi.com.br/json/last/USD-BRL)
- Salva no banco SQLite os campos da cotação

### Cliente (`client.go`)

- Realiza uma requisição HTTP ao servidor (`/cotacao`)
- Recebe apenas o campo `"bid"` da cotação
- Salva em `cotacao.txt` no formato: Dólar: {valor}

---

## Requisitos (Português)

- O `client.go` deve fazer uma requisição HTTP ao `server.go` solicitando a **cotação do dólar**.
- O `server.go` deve consumir a API de câmbio no endereço: [https://economia.awesomeapi.com.br/json/last/USD-BRL](https://economia.awesomeapi.com.br/json/last/USD-BRL)  
  e retornar o resultado em formato JSON para o cliente.
- Usando o package **`context`**, o `server.go` deve registrar cada cotação recebida no **SQLite**:
  - Timeout máximo para chamar a API de cotação: **200ms**
  - Timeout máximo para persistir os dados no banco: **10ms**
- O `client.go` deve receber apenas o **valor atual do câmbio** (campo `"bid"` do JSON).
  - Timeout máximo para a resposta do servidor: **300ms**
- Todos os contextos devem logar erro caso o tempo seja insuficiente
- O `client.go` deve salvar a cotação atual em um arquivo `cotacao.txt` no formato: `Dólar: {valor}`
- O endpoint necessário no `server.go` será **`/cotacao`**, e o servidor HTTP deve rodar na porta **8080**

---

## USD Exchange Rate

This project consists of two Go programs: a **server (`server.go`)** and a **client (`client.go`)** to fetch and store the USD-BRL exchange rate using an external API and SQLite.

---

## Features

### Server (`server.go`)

- Runs an HTTP server on port **8080**
- Endpoint: `/cotacao`
- Consumes the external API: [AwesomeAPI USD-BRL](https://economia.awesomeapi.com.br/json/last/USD-BRL)
- Stores exchange rate fields in SQLite

### Client (`client.go`)

- Makes an HTTP request to the server (`/cotacao`) with a **300ms timeout**
- Receives only the `"bid"` field
- Saves in `cotacao.txt` as: Dollar: {value}

---

## Requirements (English)

- `client.go` must make an HTTP request to `server.go` requesting the **USD-BRL exchange rate**
- `server.go` must consume the API at: [https://economia.awesomeapi.com.br/json/last/USD-BRL](https://economia.awesomeapi.com.br/json/last/USD-BRL)  
  and return the result in JSON to the client
- Using **`context`**, `server.go` must store each exchange rate in **SQLite**:
  - Maximum timeout for the API call: **200ms**
  - Maximum timeout for writing to the database: **10ms**
- `client.go` should only receive the **current exchange rate** (`"bid"`)
  - Maximum timeout for server response: **300ms**
- All contexts must log an error if the execution time exceeds the timeout
- `client.go` must save the current exchange rate in `cotacao.txt` as `Dollar: {value}`
- The required endpoint in `server.go` is **`/cotacao`**, and the server must run on port **8080**
