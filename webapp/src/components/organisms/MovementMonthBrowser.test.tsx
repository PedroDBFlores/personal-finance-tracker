import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, within } from "@solidjs/testing-library";
import { MovementMonthBrowser } from "./MovementMonthBrowser";
import * as api from "../../api";

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof api>();
  return {
    ...actual,
    listMovementMonths: vi.fn(),
    listMovementsByMonth: vi.fn(),
  };
});

const months: api.MovementMonth[] = [
  { year: 2025, month: 2 },
  { year: 2025, month: 1 },
];

const tick = () => Promise.resolve();

beforeEach(() => {
  vi.mocked(api.listMovementMonths).mockResolvedValue(months);
  vi.mocked(api.listMovementsByMonth).mockImplementation((accountId: string, year: number, month: number) =>
    Promise.resolve(
      year === 2025 && month === 2
        ? [
            { id: "9", account_id: accountId, description: "Feb Salary", value: "1100.00", type: "Credit", date: "2025-02-02T00:00:00Z", category: "Income" },
            { id: "10", account_id: accountId, description: "Feb Groceries", value: "50.00", type: "Debit", date: "2025-02-03T00:00:00Z", category: "Food" },
          ]
        : [{ id: "1", account_id: accountId, description: "Jan Salary", value: "1000.00", type: "Credit", date: "2025-01-02T00:00:00Z", category: "" }],
    ),
  );
});

describe("MovementMonthBrowser", () => {
  it("defaults to the most recent month and shows its movements", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);

    expect(await screen.findByText("Feb Salary")).toBeInTheDocument();
    expect(api.listMovementMonths).toHaveBeenCalledWith("1");
    expect(api.listMovementsByMonth).toHaveBeenCalledWith("1", 2025, 2);
    expect(screen.getByRole("combobox", { name: /month/i })).toHaveValue("2025-2");
  });

  it("loads the movements of the picked month", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    fireEvent.change(screen.getByRole("combobox", { name: /month/i }), { target: { value: "2025-1" } });
    await tick();

    expect(await screen.findByText("Jan Salary")).toBeInTheDocument();
    expect(api.listMovementsByMonth).toHaveBeenCalledWith("1", 2025, 1);
  });

  it("shows each movement as a row with its type pill and value", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    const row = (await screen.findByText("Feb Salary")).closest("li")!;
    expect(within(row).getByText("Credit")).toBeInTheDocument();
    expect(within(row).getByText(/1100\.00/)).toBeInTheDocument();
  });

  it("shows the category pill on movements that have one", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    const salaryRow = (await screen.findByText("Feb Salary")).closest("li")!;
    expect(within(salaryRow).getByText("Income")).toBeInTheDocument();
    const groceriesRow = screen.getByText("Feb Groceries").closest("li")!;
    expect(within(groceriesRow).getByText("Food")).toBeInTheDocument();
  });

  it("filters the movements by category", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    fireEvent.change(screen.getByRole("combobox", { name: /category/i }), { target: { value: "Food" } });
    await tick();

    expect(screen.queryByText("Feb Salary")).not.toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();

    fireEvent.change(screen.getByRole("combobox", { name: /category/i }), { target: { value: "" } });
    await tick();

    expect(screen.getByText("Feb Salary")).toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();
  });

  it("filters the movements by text (case-insensitive description match)", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    fireEvent.input(screen.getByLabelText(/filter text/i), { target: { value: "groceries" } });
    await tick();

    expect(screen.queryByText("Feb Salary")).not.toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();

    fireEvent.input(screen.getByLabelText(/filter text/i), { target: { value: "" } });
    await tick();

    expect(screen.getByText("Feb Salary")).toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();
  });

  it("filters the movements by type", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    fireEvent.change(screen.getByRole("combobox", { name: /filter type/i }), { target: { value: "Debit" } });
    await tick();

    expect(screen.queryByText("Feb Salary")).not.toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();

    fireEvent.change(screen.getByRole("combobox", { name: /filter type/i }), { target: { value: "Credit" } });
    await tick();

    expect(screen.getByText("Feb Salary")).toBeInTheDocument();
    expect(screen.queryByText("Feb Groceries")).not.toBeInTheDocument();

    fireEvent.change(screen.getByRole("combobox", { name: /filter type/i }), { target: { value: "" } });
    await tick();

    expect(screen.getByText("Feb Salary")).toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();
  });

  it("filters the movements by date range", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    // Feb Salary is on 2025-02-02, Feb Groceries on 2025-02-03
    fireEvent.input(screen.getByLabelText(/from date/i), { target: { value: "2025-02-03" } });
    await tick();

    expect(screen.queryByText("Feb Salary")).not.toBeInTheDocument();
    expect(screen.getByText("Feb Groceries")).toBeInTheDocument();

    fireEvent.input(screen.getByLabelText(/from date/i), { target: { value: "" } });
    fireEvent.input(screen.getByLabelText(/to date/i), { target: { value: "2025-02-02" } });
    await tick();

    expect(screen.getByText("Feb Salary")).toBeInTheDocument();
    expect(screen.queryByText("Feb Groceries")).not.toBeInTheDocument();
  });

  it("shows a hint when no movement matches the filters", async () => {
    render(() => <MovementMonthBrowser accountId="1" />);
    await screen.findByText("Feb Salary");

    fireEvent.input(screen.getByLabelText(/filter text/i), { target: { value: "nonexistent" } });
    await tick();

    expect(screen.queryByText("Feb Salary")).not.toBeInTheDocument();
    expect(screen.getByText(/no movements match/i)).toBeInTheDocument();
  });

  it("shows an empty state when the account has no movements", async () => {
    vi.mocked(api.listMovementMonths).mockResolvedValue([]);
    render(() => <MovementMonthBrowser accountId="1" />);

    expect(await screen.findByText(/no movements yet/i)).toBeInTheDocument();
    expect(api.listMovementsByMonth).not.toHaveBeenCalled();
  });

  it("shows an error when loading months fails", async () => {
    vi.mocked(api.listMovementMonths).mockRejectedValue(new Error("boom"));
    render(() => <MovementMonthBrowser accountId="1" />);

    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("boom"));
  });
});
