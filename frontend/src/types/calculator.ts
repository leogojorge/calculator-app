export type CalculatorOperation =
  | "add"
  | "sub"
  | "mul"
  | "div"
  | "pow"
  | "sqrt"
  | "percent";

export type Operation = CalculatorOperation;

export interface CalculateRequest {
  operation: CalculatorOperation;
  a: string;
  b?: string;
}

export interface CalculateResponse {
  operation: CalculatorOperation;
  a: string;
  b?: string;
  result: string;
}

export interface ApiErrorDetail {
  code: string;
  message: string;
  field?: string;
}

export interface ApiErrorResponse {
  error: ApiErrorDetail;
}

export interface HealthResponse {
  status: string;
}

export interface OperationMeta {
  value: CalculatorOperation;
  label: string;
  symbol: string;
  isBinary: boolean;
}

export const OPERATIONS: OperationMeta[] = [
  { value: "add", label: "Addition", symbol: "+", isBinary: true },
  { value: "sub", label: "Subtraction", symbol: "−", isBinary: true },
  { value: "mul", label: "Multiplication", symbol: "×", isBinary: true },
  { value: "div", label: "Division", symbol: "÷", isBinary: true },
  { value: "pow", label: "Exponentiation", symbol: "^", isBinary: true },
  { value: "percent", label: "Percentage", symbol: "%", isBinary: true },
  { value: "sqrt", label: "Square Root", symbol: "√", isBinary: false },
];

export function isBinaryOperation(op: CalculatorOperation): boolean {
  return OPERATIONS.find((item) => item.value === op)?.isBinary ?? true;
}