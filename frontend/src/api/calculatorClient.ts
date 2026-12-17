import type {
  ApiErrorResponse,
  CalculateRequest,
  CalculateResponse,
} from "../types/calculator";

const DEFAULT_TIMEOUT_MS = 10_000;

export class CalculatorApiError extends Error {
  public readonly status: number;
  public readonly code: string;
  public readonly field?: string;

  constructor(message: string, status: number, code: string, field?: string) {
    super(message);
    this.name = "CalculatorApiError";
    this.status = status;
    this.code = code;
    this.field = field;
  }
}

export function getBaseUrl(): string {
  const envUrl = import.meta.env.VITE_API_BASE_URL as string | undefined;
  if (envUrl === undefined) {
    return "";
  }
  return envUrl.trim().replace(/\/+$/, "");
}

function isTimeoutError(err: unknown): boolean {
  if (err instanceof DOMException && err.name === "TimeoutError") {
    return true;
  }
  if (err instanceof Error && err.name === "TimeoutError") {
    return true;
  }
  return false;
}

export async function calculate(
  payload: CalculateRequest,
  baseUrl: string = getBaseUrl(),
  timeoutMs: number = DEFAULT_TIMEOUT_MS
): Promise<CalculateResponse> {

  const url = `${baseUrl}/api/v1/calculate`;
  let response: Response;

  try {
    response = await fetch(url, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
      },
      body: JSON.stringify(payload),
      signal: AbortSignal.timeout(timeoutMs),
    });
  } catch (err) {
    if (isTimeoutError(err)) {
      throw new CalculatorApiError(
        "The calculator service took too long to respond. Please try again.",
        408,
        "TIMEOUT"
      );
    }
    throw new CalculatorApiError(
      "Unable to reach the calculator service. Check if the backend is running.",
      0,
      "NETWORK_ERROR"
    );
  }

  let data: unknown;
  try {
    data = await response.json();
  } catch {
    throw new CalculatorApiError(
      "Received an invalid response from the server.",
      response.status,
      "INVALID_RESPONSE"
    );
  }

  if (!response.ok) {
    const errBody = data as Partial<ApiErrorResponse> | undefined;
    const code = errBody?.error?.code ?? "API_ERROR";
    const message =
      errBody?.error?.message ?? "Request failed with an unexpected error.";
    const field = errBody?.error?.field;
    throw new CalculatorApiError(message, response.status, code, field);
  }

  return data as CalculateResponse;
}