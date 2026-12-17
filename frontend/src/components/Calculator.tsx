import type { FormEvent } from "react";
import { useCalculator } from "../hooks/useCalculator";
import { OPERATIONS, isBinaryOperation, type Operation } from "../types/calculator";

function getOperandLabels(operation: Operation, binary: boolean): {
  labelA: string;
  labelB: string;
  formulaHint: string;
} {
  switch (operation) {
    case "pow":
      return {
        labelA: "Base",
        labelB: "Exponent",
        formulaHint: "Base ^ Exponent (A ^ B)",
      };
    case "percent":
      return {
        labelA: "Value",
        labelB: "Percent (%)",
        formulaHint: "(Value × Percent) ÷ 100",
      };
    case "sqrt":
      return {
        labelA: "Value",
        labelB: "Operand B",
        formulaHint: "√Value",
      };
    case "add":
      return {
        labelA: "Operand A",
        labelB: "Operand B",
        formulaHint: "A + B",
      };
    case "sub":
      return {
        labelA: "Operand A",
        labelB: "Operand B",
        formulaHint: "A - B",
      };
    case "mul":
      return {
        labelA: "Operand A",
        labelB: "Operand B",
        formulaHint: "A × B",
      };
    case "div":
      return {
        labelA: "Operand A",
        labelB: "Operand B",
        formulaHint: "A ÷ B",
      };
    default:
      return {
        labelA: binary ? "Operand A" : "Value",
        labelB: "Operand B",
        formulaHint: "A op B",
      };
  }
}

export function Calculator() {
  const {
    operation,
    operandA,
    operandB,
    result,
    error,
    isLoading,
    setOperation,
    setOperandA,
    setOperandB,
    submitCalculation,
    clearAll,
  } = useCalculator();

  const binary = isBinaryOperation(operation);
  const { labelA, labelB, formulaHint } = getOperandLabels(operation, binary);
  const activeOp = OPERATIONS.find((op) => op.value === operation);

  async function handleSubmit(e: FormEvent<HTMLFormElement>) {
    e.preventDefault();
    await submitCalculation();
  }

  return (
    <main className="min-h-screen bg-slate-100 flex items-center justify-center p-4">
      <section
        aria-label="Calculator"
        className="w-full max-w-md bg-white rounded-2xl shadow-md border border-slate-200 p-6 space-y-5"
      >
        <header className="space-y-1">
          <h1 className="text-2xl font-bold text-slate-900">Calculator</h1>
          <p className="text-sm text-slate-500">
            Powered by Go REST microservice
          </p>
        </header>

        <form onSubmit={handleSubmit} className="space-y-4" noValidate>
          <div>
            <span className="block text-sm font-medium text-slate-700 mb-2">
              Operation
            </span>
            <div className="grid grid-cols-4 sm:grid-cols-7 gap-2">
              {OPERATIONS.map((op) => {
                const active = op.value === operation;
                return (
                  <button
                    key={op.value}
                    type="button"
                    aria-label={op.label}
                    aria-pressed={active}
                    title={op.label}
                    onClick={() => setOperation(op.value)}
                    className={`py-2 px-2 rounded-lg text-sm font-semibold border transition cursor-pointer ${
                      active
                        ? "bg-blue-600 text-white border-blue-600"
                        : "bg-slate-50 text-slate-700 border-slate-300 hover:bg-slate-100"
                    }`}
                  >
                    {op.symbol}
                  </button>
                );
              })}
            </div>
            <p
              data-testid="operation-hint"
              className="mt-2 text-xs text-slate-500"
            >
              {activeOp ? `${activeOp.label}: ` : ""}
              {formulaHint}
            </p>
          </div>

          <div className="grid grid-cols-1 sm:grid-cols-2 gap-3">
            <div>
              <label
                htmlFor="operand-a"
                className="block text-sm font-medium text-slate-700 mb-1"
              >
                {labelA}
              </label>
              <input
                id="operand-a"
                type="text"
                inputMode="decimal"
                value={operandA}
                onChange={(e) => setOperandA(e.target.value)}
                placeholder="0"
                className="w-full rounded-lg border border-slate-300 px-3 py-2 text-slate-900 focus:outline-none focus:ring-2 focus:ring-blue-500"
              />
            </div>

            {binary && (
              <div>
                <label
                  htmlFor="operand-b"
                  className="block text-sm font-medium text-slate-700 mb-1"
                >
                  {labelB}
                </label>
                <input
                  id="operand-b"
                  type="text"
                  inputMode="decimal"
                  value={operandB}
                  onChange={(e) => setOperandB(e.target.value)}
                  placeholder="0"
                  className="w-full rounded-lg border border-slate-300 px-3 py-2 text-slate-900 focus:outline-none focus:ring-2 focus:ring-blue-500"
                />
              </div>
            )}
          </div>

          <div className="flex flex-col sm:flex-row gap-2 pt-1">
            <button
              type="submit"
              disabled={isLoading}
              className="flex-1 bg-blue-600 hover:bg-blue-700 disabled:bg-blue-400 text-white font-semibold py-2.5 px-4 rounded-lg transition cursor-pointer"
            >
              {isLoading ? "Calculating..." : "Calculate"}
            </button>
            <button
              type="button"
              onClick={clearAll}
              disabled={isLoading}
              className="sm:w-24 bg-slate-100 hover:bg-slate-200 disabled:opacity-50 text-slate-700 font-medium py-2.5 px-4 rounded-lg border border-slate-300 transition cursor-pointer"
            >
              Clear
            </button>
          </div>
        </form>

        {error && (
          <div
            role="alert"
            className="rounded-lg bg-red-50 border border-red-200 px-4 py-3 text-sm text-red-700"
          >
            {error}
          </div>
        )}

        {result !== null && !error && (
          <div
            aria-live="polite"
            className="rounded-lg bg-emerald-50 border border-emerald-200 px-4 py-3"
          >
            <span className="block text-xs uppercase tracking-wide text-emerald-700 font-semibold">
              Result
            </span>
            <span className="text-2xl font-bold text-emerald-950 break-all">
              {result}
            </span>
          </div>
        )}
      </section>
    </main>
  );
}