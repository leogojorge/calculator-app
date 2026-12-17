import { useState } from "react";
import { CalculatorApiError, calculate } from "../api/calculatorClient";
import {
  type CalculatorOperation,
  isBinaryOperation,
} from "../types/calculator";

interface UseCalculatorResult {
  operation: CalculatorOperation;
  operandA: string;
  operandB: string;
  result: string | null;
  error: string | null;
  isLoading: boolean;
  setOperation: (op: CalculatorOperation) => void;
  setOperandA: (val: string) => void;
  setOperandB: (val: string) => void;
  submitCalculation: () => Promise<void>;
  clearAll: () => void;
}

const DECIMAL_PATTERN = /^[+-]?(?:\d+(?:\.\d*)?|\.\d+)$/;
const RATIONAL_PATTERN = /^[+-]?\d+\/[+-]?\d+$/;

function normalizeNumericString(raw: string): string | null {
  const trimmed = raw.trim();
  if (trimmed === "") {
    return null;
  }
  if (DECIMAL_PATTERN.test(trimmed) || RATIONAL_PATTERN.test(trimmed)) {
    return trimmed;
  }
  return null;
}

export function useCalculator(): UseCalculatorResult {
  const [operation, setOperationState] = useState<CalculatorOperation>("add");
  const [operandA, setOperandAState] = useState<string>("");
  const [operandB, setOperandBState] = useState<string>("");
  const [result, setResult] = useState<string | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);

  function setOperation(op: CalculatorOperation) {
    setOperationState(op);
    setError(null);
  }

  function setOperandA(val: string) {
    setOperandAState(val);
    if (error) setError(null);
  }

  function setOperandB(val: string) {
    setOperandBState(val);
    if (error) setError(null);
  }

  function clearAll() {
    setOperandAState("");
    setOperandBState("");
    setResult(null);
    setError(null);
  }

  async function submitCalculation() {
    setError(null);
    setResult(null);

    const a = normalizeNumericString(operandA);
    if (a === null) {
      setError("Please enter a valid number for Operand A.");
      return;
    }

    const binary = isBinaryOperation(operation);
    let b: string | undefined;

    if (binary) {
      const parsedB = normalizeNumericString(operandB);
      if (parsedB === null) {
        setError("Please enter a valid number for Operand B.");
        return;
      }
      b = parsedB;
    }

    setIsLoading(true);
    try {
      const response = await calculate({
        operation,
        a,
        ...(binary ? { b } : {}),
      });
      setResult(response.result);
    } catch (err) {
      if (err instanceof CalculatorApiError) {
        setError(err.message);
      } else {
        setError("An unexpected error occurred.");
      }
    } finally {
      setIsLoading(false);
    }
  }

  return {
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
  };
}