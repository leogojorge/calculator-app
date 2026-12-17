# Development Prompts & AI Collaboration Log

This document outlines the key prompts, architectural discussions, and iterative refinements used during the development of the **Calculator App** (Go + React/TypeScript).

---

## 1. Precision Strategy: `math/big.Rat` vs `shopspring/decimal`

* **Goal:** Choose the best numeric representation for high-precision API calculations without losing precision in repeating decimals or chained operations.
* **Prompt Focus:** Compare the practical impact of Go's standard library `math/big.Rat` against `shopspring/decimal` for API operations (`add`, `sub`, `mul`, `div`, `pow`, `sqrt`, `percent`), focusing on calculation accuracy rather than currency conversion.
* **Outcome:** Adopted **`math/big.Rat`** for zero-dependency portability, exact rational arithmetic (`1/3 * 3 == 1`), and explicit formatting control via `FormatRat`, using high-precision big.Float (256-bit) for sqrt of non-squares, and falling back to IEEE 754 math.Pow (float64) for fractional exponents in pow.

---

## 2. Backend Hardening & String-Based API Contract

* **Goal:** Eliminate binary floating-point drift and harden request validation in the Go HTTP layer.
* **Prompt Focus:**
  1. Migrate JSON contract operands (`a`, `b`) and `result` from `float64` to `string`, parsing directly into `*big.Rat`.
  2. Cap request bodies at **1 MB** using `http.MaxBytesReader(w, r.Body, 1<<20)`.
  3. Reject trailing tokens/extra JSON objects after the main payload (`dec.Decode(&extra) != io.EOF`).
  4. Reject operand `"b"` on unary operations (`sqrt`) with `400 INVALID_INPUT`.
  5. Add `ErrInvalidPower` in `calc.go` for negative bases with fractional exponents and map it to `422 INVALID_POWER` in `handler.go`.
* **Outcome:** Updated `backend/internal/calc/calc.go`, `backend/internal/httpx/handler.go`, and their corresponding unit test suites (`calc_test.go` and `handler_test.go`).

---

## 3. Frontend UX, Accessibility & Test Coverage

* **Goal:** Make operation semantics clear on both desktop and mobile (without relying on hover tooltips) and expand automated test coverage.
* **Prompt Focus:**
  1. Add dynamic operand labels per operation (`Base` / `Exponent` for `pow`, `Value` / `Percent (%)` for `percent`, `Value` for `sqrt`, and `Operand A` / `Operand B` for other binary operations).
  2. Add a visible formula hint (`operation-hint`) and `aria-label` attributes on all operation buttons.
  3. Switch inputs to `type="text"` with `inputMode="decimal"` and migrate `useCalculator.ts` / `types/calculator.ts` to validate and send strings without calling `Number(...)`.
  4. Expand `Calculator.test.tsx` to cover:
     * **Clear** button resetting inputs, result, and errors.
     * Loading state (**Calculating...** with disabled submit button while `fetch` is pending).
     * Network/rejection error handling (`mockRejectedValueOnce`).
     * Complete flows for `pow` and `percent`.
* **Outcome:** Updated `Calculator.tsx`, `useCalculator.ts`, `calculator.ts`, and `Calculator.test.tsx`, aligning accessible button queries (`Division`, `Exponentiation`, `Percentage`).

---

## 4. Docker/Nginx Reverse Proxy & Fetch Timeout

* **Goal:** Fix production routing conflicts between `nginx.conf` and `calculatorClient.ts`, and prevent the UI from hanging indefinitely on stalled requests.
* **Prompt Focus:**
  1. Allow an empty `VITE_API_BASE_URL` (`""`) in `getBaseUrl()` so production builds send relative requests (`/api/v1/calculate`) through Nginx without forcing `http://localhost:18080` or triggering CORS.
  2. Add `AbortSignal.timeout(10000)` to `fetch` in `calculatorClient.ts` with explicit `TIMEOUT` error handling.
* **Outcome:** Updated `frontend/src/api/calculatorClient.ts` and documented Vite dev-server proxy configuration for local development.

---

## 5. Debugging Local Contract Mismatch

* **Goal:** Resolve `"Request body must be valid JSON."` occurring when running `go run` and `npm run dev` separately.
* **Prompt Focus:** Diagnose the raw decode error (`json: cannot unmarshal number into Go struct field CalculateRequest.a of type string`).
* **Outcome:** Confirmed the backend was already updated to expect string operands while the running frontend bundle was still sending numeric JSON values, resolving the mismatch by syncing `types/calculator.ts` and `useCalculator.ts` and restarting the Vite dev server.

---

## 6. Automated Senior Code Review Workflow (Custom AI Skill)

* **Goal:** Pressure-test the implementation against an international Senior Payments Engineer hiring bar before submission.
* **Approach:** Used a custom AI review skill configured as a Principal Engineer / Hiring Manager persona following a strict 3-step workflow:
  1. **Context & Clarification Gate:** Force explicit answers on numeric precision, scope, and assumptions before evaluating code.
  2. **Pillar Audit:** Review alignment with Sezzle's domain (payments/accuracy), architecture & trade-offs, engineering quality, test coverage, and documentation.
  3. **Prioritized Action Plan:** Produce concrete, justified fixes ranked by severity (*Critical / High / Nice-to-have*).
* **Key Catches Applied from Review:**
  * Migrated numeric transport from `float64` to exact `*big.Rat` + string JSON payloads.
    * Coming from a C# background where decimal is the standard choice for financial/exact arithmetic, the AI review helped me spot the float64 risk early and translate that same precision mindset to Go's standard library using *big.Rat.
  * Added 1 MB body cap, trailing-token rejection, strict unary `sqrt` validation, and `ErrInvalidPower`.
  * Improved frontend mobile UX (dynamic labels, formula hint, `aria-label`), added request timeout (`AbortSignal.timeout`), and expanded test coverage across both layers.