# Calculator App (Go + React/TypeScript)

A high-precision full-stack calculator built with **Go** (standard library, `math/big.Rat`) on the backend and **React + TypeScript + Vite** on the frontend, supporting both local development and containerized deployment via Docker and Nginx.

## Architecture and Design Decisions

* **Lossless numeric transport:** The HTTP contract uses string values for "a", "b", and "result" on POST /api/v1/calculate, parsing operands into *big.Rat on the backend to avoid binary floating-point drift during intermediate arithmetic.
* **Simplicity and clarity over fraction output:** Exact fractions such as `1/3` are formatted to a maximum of 18 decimal places with trailing zeros trimmed, rather than returning symbolic fraction strings in JSON responses (like "23/3"). This prioritizes code maintainability and avoids confusing end users who expect standard decimal numbers in the response with the trade-off of losing precision only on periodic decimal results.
* **Fractional exponents (`pow`):** While basic arithmetic and integer exponents use exact arbitrary-precision rational math (`math/big.Rat`), fractional exponents (e.g., `9^0.5`) fall back to IEEE 754 `math.Pow` (`float64`). This is a deliberate trade-off to keep the implementation simple and fast, though it means fractional powers are subject to standard floating-point precision limits.
* **Exponent bounds:** Integer exponents are capped at `[-100,000, 100,000]` to prevent excessive memory allocation and CPU usage (e.g., DoS via huge powers).
* **Square root (`sqrt`):** The `b` operand is optional and rejected if provided when calling `sqrt` to keep the API contract strict and unambiguous.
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
* `POST /api/v1/calculate` — Executes a calculation using string operands. Examples with `add` and `pow` operations.
  
```bash 
curl --location 'http://localhost:18080/api/v1/calculate' \
--header 'Content-Type: application/json' \
--data '{
    "operation": "add",
    "a": "0.1",
    "b": "0.2"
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

Clone the repository and enter the folder:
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

Report
```text
calculator-app/cmd/api/main.go:16:              withCORS                0.0%
calculator-app/cmd/api/main.go:30:              main                    0.0%
calculator-app/internal/calc/calc.go:27:        ParseRat                100.0%
calculator-app/internal/calc/calc.go:40:        FormatRat               57.1%
calculator-app/internal/calc/calc.go:53:        trimTrailingZeros       100.0%
calculator-app/internal/calc/calc.go:61:        Add                     0.0%
calculator-app/internal/calc/calc.go:65:        Sub                     100.0%
calculator-app/internal/calc/calc.go:69:        Mul                     100.0%
calculator-app/internal/calc/calc.go:73:        Div                     100.0%
calculator-app/internal/calc/calc.go:80:        Percent                 100.0%
calculator-app/internal/calc/calc.go:87:        Pow                     47.8%
calculator-app/internal/calc/calc.go:139:       Sqrt                    64.3%
calculator-app/internal/calc/calc.go:166:       intSqrtExact            80.0%
calculator-app/internal/httpx/handler.go:58:    isBinary                100.0%
calculator-app/internal/httpx/handler.go:67:    writeJSON               100.0%
calculator-app/internal/httpx/handler.go:73:    writeError              100.0%
calculator-app/internal/httpx/handler.go:83:    HealthHandler           50.0%
calculator-app/internal/httpx/handler.go:91:    CalculateHandler        77.4%
total:                                          (statements)            60.9%
```

### Frontend

```bash
npm run test -- --coverage
```

Report
```text
 % Coverage report from v8
----------------------|---------|----------|---------|---------|--------------------
File                  | % Stmts | % Branch | % Funcs | % Lines | Uncovered Line #s
----------------------|---------|----------|---------|---------|--------------------
All files             |   85.86 |    69.01 |   90.47 |   85.86 |
 src                  |       0 |        0 |       0 |       0 |
  App.tsx             |       0 |        0 |       0 |       0 | 1-7
  main.tsx            |       0 |        0 |       0 |       0 | 1-10
 src/api              |   77.21 |    57.89 |     100 |   77.21 |
  calculatorClient.ts |   77.21 |    57.89 |     100 |   77.21 | ...-37,61-66,78-83
 src/components       |   91.97 |       84 |     100 |   91.97 |
  Calculator.tsx      |   91.97 |       84 |     100 |   91.97 | 36-40,42-46,54-58
 src/hooks            |   92.22 |    68.18 |     100 |   92.22 |
  useCalculator.ts    |   92.22 |    68.18 |     100 |   92.22 | ...4,72-74,100-101
 src/types            |     100 |    66.66 |     100 |     100 |
  calculator.ts       |     100 |    66.66 |     100 |     100 | 57
----------------------|---------|----------|---------|---------|--------------------
```

## AI Collaboration

See [PROMPTS.md](PROMPTS.md) for the key prompts, architectural trade-offs, and debugging notes used during development.