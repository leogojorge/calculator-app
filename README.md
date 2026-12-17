# Calculator App (Go + React/TypeScript)

A high-precision full-stack calculator built with **Go** (standard library, `math/big.Rat`) on the backend and **React + TypeScript + Vite** on the frontend, supporting both local development and containerized deployment via Docker and Nginx.

## Architecture and Design Decisions

* **Lossless numeric transport:** The HTTP contract uses string values for "a", "b", and "result" on POST /api/v1/calculate, parsing operands into *big.Rat on the backend to avoid binary floating-point drift during intermediate arithmetic.
* **Simplicity and clarity over fraction output:** When formatting results up to the configured decimal limit (maxDecimals), repeating or non-terminating decimals (such as 23 / 3) are rounded to maxDecimals decimal places instead of returning a fraction string (like "23/3"). This prioritizes code maintainability and avoids confusing end users who expect standard decimal numbers in the response with the trade-off off losing precision only on periodic decimal results.
* **Supported operations:**
  * Binary operations: `add` (`+`), `sub` (`−`), `mul` (`×`), `div` (`÷`), `pow` (`^`), and `percent` (`%`, computed as `(a * b) / 100`).
  * Unary operation: `sqrt` (`√`), rejecting operand `"b"`.
* **Strict validation and error handling:**
  * Request body size capped at **1 MB** via `http.MaxBytesReader`.
  * Unknown fields rejected (`DisallowUnknownFields`) along with trailing tokens or extra JSON values after the first object (`io.EOF`).
  * Operand `"b"` rejected on unary `sqrt` requests with `400` (`INVALID_INPUT`).
  * Dedicated `ErrInvalidPower` error for negative bases raised to fractional exponents, mapped to `422` (`INVALID_POWER`).
* **Frontend UX and network resilience:**
  * Dynamic operand labels per operation (`Base` and `Exponent` for `pow`; `Value` and `Percent (%)` for `percent`; `Operand A` and `Operand B` for other binary operations; `Value` for `sqrt`), plus a visible formula hint and `aria-label` attributes on operation buttons.
  * Request timeout via `AbortSignal.timeout(10000)` so the UI does not remain stuck in `"Calculating..."` if a request stalls.
  * Empty base URL support (`""`) for same-origin reverse proxy routing in production without CORS overhead.

## API Endpoints

* `GET /health` — Health check returning `200 OK` with `{"status":"ok"}`.
* `POST /api/v1/calculate` — Executes a calculation using string operands. Exemples with `add` and `pow` operations
  
```bash 
curl --location 'http://localhost:18080/api/v1/calculate' \
--header 'Content-Type: application/json' \
--data '{
    "operation": "add",
    "a": "10",
    "b": "2"
}'
```
Success response (`200 OK`):
```json
{
  "operation": "add",
  "a": "0.1",
  "b": "0.2",
  "result": "0.3"
}
```

```bash
curl --location 'http://localhost:18080/api/v1/calculate' \
--header 'Content-Type: application/json' \
--data '{
    "operation": "pow",
    "a": "2",
    "b": "4"
}'
```
Success response
```json
{
    "operation": "pow",
    "a": "2",
    "b": "4",
    "result": "16"
}
```

## Running Locally

Download the code and access the folder
```bash
git clone https://github.com/leogojorge/calculator-app.git

cd calculator-app
```

### Backend (Go — port `18080`)

```bash
cd backend
go test ./...
go run ./cmd/api
```

Optional backend environment variables:
* `PORT` (default: `18080`)
* `ALLOWED_ORIGIN` (default: `*`)

### Frontend (React + Vite)

```bash
cd frontend
npm install
npm run test
npm run dev
```

When running the Go backend on `http://localhost:18080` and the Vite dev server separately, no configuration is needed since the Vite dev server proxies /api and /health requests to http://localhost:18080.

## Running with Docker / Nginx

In containerized production deployments, **Nginx** serves the built frontend and reverse-proxies `/api/` (and `/health`) to the `backend` service on port `18080`, keeping traffic same-origin (`VITE_API_BASE_URL=""`).

```bash
docker compose up --build
```

## Project Structure

```text
├── backend/
│   ├── cmd/api/main.go
│   └── internal/
│       ├── calc/
│       │   ├── calc.go
│       │   └── calc_test.go
│       └── httpx/
│           ├── handler.go
│           └── handler_test.go
├── frontend/
│   └── src/
│       ├── api/calculatorClient.ts
│       ├── components/Calculator.tsx
│       ├── hooks/useCalculator.ts
│       ├── types/calculator.ts
│       └── test/Calculator.test.tsx
└── README.md
```

## Postman Collection

There is a Postman collection attached at ./CalculatorApi.postman_collection.json with all the operations handled by the API.

## Test coverage report
### Backend
The coverage.out file is ignored in .gitignore; run the commands below to reproduce the report.

```bash 
#to generate the report
go test -v -coverprofile="coverage.out" ./... 

#to format 
go tool cover -func="coverage.out"
```

### Frontend

```bash
npm run test -- --coverage
```

## AI Collaboration

See [PROMPTS.md](PROMPTS.md) for the key prompts, architectural trade-offs, and debugging notes used during development.