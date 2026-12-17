import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, within } from "@solidjs/testing-library";
import { BudgetOverview } from "./BudgetOverview";
import * as api from "../../api";

vi.mock("../../api", async (importOriginal) => {
  const actual = await importOriginal<typeof api>();
  return {
    ...actual,
    listBudgets: vi.fn(),
    listMovementsByMonth: vi.fn(),
    deleteBudget: vi.fn(),
  };
});

const now = new Date();
const curYear = now.getFullYear();
const curMonth = now.getMonth() + 1;
const prev = new Date(curYear, now.getMonth() - 1, 1);
const prevYear = prev.getFullYear();
const prevMonth = prev.getMonth() + 1;
const prevValue = `${prevYear}-${String(prevMonth).padStart(2, "0")}`;

const budgets: api.Budget[] = [
  { id: "1", account_id: "1", category: "Groceries", year: curYear, month: curMonth, amount: "400.00" },
  { id: "2", account_id: "1", category: "Rent", year: curYear, month: curMonth, amount: "1000.00" },
  { id: "3", account_id: "1", category: "Old category", year: prevYear, month: prevMonth, amount: "50.00" },
];

const movements: api.Movement[] = [
  { id: "m1", account_id: "1", description: "Supermarket", value: "150.00", type: "Debit", date: "2025-01-02T00:00:00Z", category: "Groceries" },
  { id: "m2", account_id: "1", description: "Market", value: "300.00", type: "Debit", date: "2025-01-03T00:00:00Z", category: "Groceries" },
  { id: "m3", account_id: "1", description: "Salary", value: "1000.00", type: "Credit", date: "2025-01-04T00:00:00Z", category: "Income" },
];

const tick = () => Promise.resolve();

beforeEach(() => {
  vi.mocked(api.listBudgets).mockResolvedValue(budgets);
  vi.mocked(api.listMovementsByMonth).mockResolvedValue(movements);
  vi.mocked(api.deleteBudget).mockResolvedValue(undefined);
});

describe("BudgetOverview", () => {
  it("shows each budget of the current month with spent vs amount and an over/under badge", async () => {
    render(() => <BudgetOverview accountId="1" />);

    const groceriesRow = (await screen.findByText("Groceries")).closest("li")!;
    // 150.00 + 300.00 debits in Groceries; the Credit movement is ignored
    expect(within(groceriesRow).getByText(/450\.00 \/ 400\.00/)).toBeInTheDocument();
    expect(within(groceriesRow).getByText("Over")).toBeInTheDocument();

    const rentRow = screen.getByText("Rent").closest("li")!;
    expect(within(rentRow).getByText(/0\.00 \/ 1000\.00/)).toBeInTheDocument();
    expect(within(rentRow).getByText("On track")).toBeInTheDocument();

    expect(api.listBudgets).toHaveBeenCalledWith("1");
    expect(api.listMovementsByMonth).toHaveBeenCalledWith("1", curYear, curMonth);
  });

  it("only shows the budgets of the selected month and reloads spending on change", async () => {
    render(() => <BudgetOverview accountId="1" />);
    await screen.findByText("Groceries");
    expect(screen.queryByText("Old category")).not.toBeInTheDocument();

    fireEvent.change(screen.getByRole("combobox", { name: /budget month/i }), { target: { value: prevValue } });
    await tick();

    expect(await screen.findByText("Old category")).toBeInTheDocument();
    expect(screen.queryByText("Groceries")).not.toBeInTheDocument();
    expect(api.listMovementsByMonth).toHaveBeenCalledWith("1", prevYear, prevMonth);
  });

  it("shows an empty state when the month has no budgets", async () => {
    vi.mocked(api.listBudgets).mockResolvedValue([]);
    render(() => <BudgetOverview accountId="1" />);

    expect(await screen.findByText(/no budgets/i)).toBeInTheDocument();
  });

  it("deletes a budget after confirming in the modal and reloads", async () => {
    render(() => <BudgetOverview accountId="1" />);
    const row = (await screen.findByText("Groceries")).closest("li")!;
    fireEvent.click(within(row).getByRole("button", { name: /delete budget groceries/i }));

    expect(await screen.findByRole("dialog")).toBeInTheDocument();
    expect(api.deleteBudget).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.deleteBudget).toHaveBeenCalledWith("1", "1"));
    await waitFor(() => expect(api.listBudgets).toHaveBeenCalledTimes(2));
  });

  it("shows an error when loading budgets fails", async () => {
    vi.mocked(api.listBudgets).mockRejectedValue(new Error("boom"));
    render(() => <BudgetOverview accountId="1" />);

    await waitFor(() => expect(screen.getByRole("alert")).toHaveTextContent("boom"));
  });
});
