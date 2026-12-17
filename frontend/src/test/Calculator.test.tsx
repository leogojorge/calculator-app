import { fireEvent, render, screen, waitFor } from "@testing-library/react";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { Calculator } from "../components/Calculator";

function createDeferred<T>() {
  let resolve!: (value: T | PromiseLike<T>) => void;
  let reject!: (reason?: unknown) => void;
  const promise = new Promise<T>((res, rej) => {
    resolve = res;
    reject = rej;
  });
  return { promise, resolve, reject };
}

describe("Calculator UI", () => {
  beforeEach(() => {
    vi.stubGlobal("fetch", vi.fn());
  });

  afterEach(() => {
    vi.unstubAllGlobals();
  });

  it("performs addition and displays result", async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({
        operation: "add",
        a: "6",
        b: "4",
        result: "10",
      }),
    } as Response);

    render(<Calculator />);

    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "6" },
    });
    fireEvent.change(screen.getByLabelText(/operand b/i), {
      target: { value: "4" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    await waitFor(() => {
      expect(screen.getByText("10")).toBeInTheDocument();
    });
  });

  it("validates missing operand before calling API", async () => {
    render(<Calculator />);

    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "10" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      /valid number for Operand B/i
    );
    expect(fetch).not.toHaveBeenCalled();
  });

  it("displays API error message on division by zero", async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: false,
      status: 422,
      json: async () => ({
        error: {
          code: "DIVISION_BY_ZERO",
          message: "Cannot divide by zero.",
          field: "b",
        },
      }),
    } as Response);

    render(<Calculator />);

    fireEvent.click(screen.getByRole("button", { name: /division/i }));
    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "8" },
    });
    fireEvent.change(screen.getByLabelText(/operand b/i), {
      target: { value: "0" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      /Cannot divide by zero/i
    );
  });

  it("hides Operand B when unary square root is selected", () => {
    render(<Calculator />);

    fireEvent.click(screen.getByRole("button", { name: /square root/i }));

    expect(screen.queryByLabelText(/operand b/i)).not.toBeInTheDocument();
    expect(screen.getByLabelText(/value/i)).toBeInTheDocument();
  });

  it("clears inputs, result, and error when Clear button is clicked", async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({
        operation: "add",
        a: "6",
        b: "4",
        result: "10",
      }),
    } as Response);

    render(<Calculator />);

    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "6" },
    });
    fireEvent.change(screen.getByLabelText(/operand b/i), {
      target: { value: "4" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByText("10")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /clear/i }));

    expect(screen.getByLabelText(/operand a/i)).toHaveValue("");
    expect(screen.getByLabelText(/operand b/i)).toHaveValue("");
    expect(screen.queryByText("10")).not.toBeInTheDocument();
  });

  it("shows Calculating... and disables submit button while request is in flight", async () => {
    const deferred = createDeferred<Response>();
    vi.mocked(fetch).mockReturnValueOnce(deferred.promise);

    render(<Calculator />);

    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "0.1" },
    });
    fireEvent.change(screen.getByLabelText(/operand b/i), {
      target: { value: "0.2" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    const loadingBtn = screen.getByRole("button", { name: /calculating\.\.\./i });
    expect(loadingBtn).toBeDisabled();

    deferred.resolve({
      ok: true,
      status: 200,
      json: async () => ({
        operation: "add",
        a: "0.1",
        b: "0.2",
        result: "0.3",
      }),
    } as Response);

    await waitFor(() => {
      expect(screen.getByRole("button", { name: /calculate/i })).toBeEnabled();
    });
    expect(screen.getByText("0.3")).toBeInTheDocument();
  });

  it("displays an error alert when fetch rejects due to network failure", async () => {
    vi.mocked(fetch).mockRejectedValueOnce(new Error("Network error"));

    render(<Calculator />);

    fireEvent.change(screen.getByLabelText(/operand a/i), {
      target: { value: "10" },
    });
    fireEvent.change(screen.getByLabelText(/operand b/i), {
      target: { value: "2" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("alert")).toBeInTheDocument();
    expect(screen.getByRole("button", { name: /calculate/i })).toBeEnabled();
  });

  it("calculates power (pow) using Base and Exponent labels", async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({
        operation: "pow",
        a: "2",
        b: "5",
        result: "32",
      }),
    } as Response);

    render(<Calculator />);

    fireEvent.click(screen.getByRole("button", { name: /^exponentiation$/i }));
    fireEvent.change(screen.getByLabelText(/^base$/i), {
      target: { value: "2" },
    });
    fireEvent.change(screen.getByLabelText(/^exponent$/i), {
      target: { value: "5" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByText("32")).toBeInTheDocument();
  });

  it("calculates percent using Value and Percent (%) labels", async () => {
    vi.mocked(fetch).mockResolvedValueOnce({
      ok: true,
      status: 200,
      json: async () => ({
        operation: "percent",
        a: "200",
        b: "10",
        result: "20",
      }),
    } as Response);

    render(<Calculator />);

    fireEvent.click(screen.getByRole("button", { name: /^percentage$/i }));
    fireEvent.change(screen.getByLabelText(/^value$/i), {
      target: { value: "200" },
    });
    fireEvent.change(screen.getByLabelText(/percent \(%\)/i), {
      target: { value: "10" },
    });
    fireEvent.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByText("20")).toBeInTheDocument();
  });
});