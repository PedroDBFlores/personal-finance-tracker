import { describe, it, expect, vi, beforeEach } from "vitest";
import { render, screen, fireEvent, waitFor, within } from "@solidjs/testing-library";
import { createRouter, memoryHistory } from "@solidjs/router";
import { routes } from "./App";
import { NavBar } from "./components/molecules/NavBar";
import * as api from "./api";

vi.mock("./api", async (importOriginal) => {
  const actual = await importOriginal<typeof api>();
  return {
    ...actual,
    listAccounts: vi.fn(),
    getAccount: vi.fn(),
    getAccountBalance: vi.fn(),
    createAccount: vi.fn(),
    updateAccount: vi.fn(),
    deleteAccount: vi.fn(),
    listMovements: vi.fn(),
    getMovement: vi.fn(),
    createMovement: vi.fn(),
    updateMovement: vi.fn(),
    deleteMovement: vi.fn(),
    listMovementMonths: vi.fn(),
    listMovementsByMonth: vi.fn(),
    listInvestments: vi.fn(),
    getInvestment: vi.fn(),
    createInvestment: vi.fn(),
    updateInvestment: vi.fn(),
    deleteInvestment: vi.fn(),
    listInvestmentTransactions: vi.fn(),
    getInvestmentTransaction: vi.fn(),
    createInvestmentTransaction: vi.fn(),
    updateInvestmentTransaction: vi.fn(),
    deleteInvestmentTransaction: vi.fn(),
    listBudgets: vi.fn(),
    getBudget: vi.fn(),
    createBudget: vi.fn(),
    updateBudget: vi.fn(),
    deleteBudget: vi.fn(),
    login: vi.fn(),
    register: vi.fn(),
  };
});

const accounts: api.Account[] = [
  { id: "1", name: "Bank A", type: "Bank", currency: "EUR", created_at: "2024-01-02T03:04:05Z" },
  { id: "2", name: "Broker B", type: "Brokerage", currency: "USD", created_at: "2024-01-02T03:04:05Z" },
];

const movements: api.Movement[] = [
  { id: "1", account_id: "1", description: "Salary", value: "1000.00", type: "Credit", date: "2024-01-02T03:04:05Z", category: "Income" },
];

const investment: api.Investment = {
  id: "inv-1",
  account_id: "1",
  name: "Vanguard ETF",
  type: "ETF",
  current_value: "760.00",
  profit_loss: "260.00",
  currency: "USD",
  purchase_date: "2024-01-02T03:04:05Z",
  maturity_date: null,
};

const investmentTransactions: api.InvestmentTransaction[] = [
  { id: "tx-1", investment_id: "inv-1", type: "Buy", amount: "0.00", quantity: "10.00", price: "100.00", date: "2024-01-02T03:04:05Z", description: "Initial Buy" },
];

const now = new Date();
const currentYear = now.getFullYear();
const currentMonth = now.getMonth() + 1;

const budgets: api.Budget[] = [
  { id: "b-1", account_id: "1", category: "Groceries", year: currentYear, month: currentMonth, amount: "400.00" },
];

function renderAt(path: string) {
  const Router = createRouter({ routes, history: memoryHistory(path) });
  return render(() => <Router />);
}

// Solid 2.0 batches signal writes to a microtask; await one so form fields are
// committed before the next interaction.
const tick = () => Promise.resolve();

beforeEach(() => {
  // auth state is real (localStorage-backed) in these tests: authenticate so
  // the route guards let the existing tests through
  api.setToken("test-token");
  api.setUnauthorizedHandler(null);
  vi.mocked(api.listAccounts).mockResolvedValue(accounts);
  vi.mocked(api.getAccount).mockResolvedValue(accounts[0]);
  vi.mocked(api.getAccountBalance).mockImplementation((id: string) =>
    Promise.resolve({
      account_id: id,
      currency: "EUR",
      movements_balance: "974.01",
      investments_balance: "1000.00",
      total_balance: "1974.01",
    }),
  );
  vi.mocked(api.createAccount).mockResolvedValue(accounts[0]);
  vi.mocked(api.updateAccount).mockResolvedValue(undefined);
  vi.mocked(api.deleteAccount).mockResolvedValue(undefined);
  vi.mocked(api.listMovements).mockResolvedValue(movements);
  vi.mocked(api.getMovement).mockResolvedValue(movements[0]);
  vi.mocked(api.createMovement).mockResolvedValue(movements[0]);
  vi.mocked(api.updateMovement).mockResolvedValue(undefined);
  vi.mocked(api.deleteMovement).mockResolvedValue(undefined);
  vi.mocked(api.listMovementMonths).mockResolvedValue([{ year: 2024, month: 1 }]);
  vi.mocked(api.listMovementsByMonth).mockResolvedValue(movements);
  vi.mocked(api.listInvestments).mockResolvedValue([investment]);
  vi.mocked(api.getInvestment).mockResolvedValue(investment);
  vi.mocked(api.createInvestment).mockResolvedValue(investment);
  vi.mocked(api.updateInvestment).mockResolvedValue(undefined);
  vi.mocked(api.deleteInvestment).mockResolvedValue(undefined);
  vi.mocked(api.listInvestmentTransactions).mockResolvedValue(investmentTransactions);
  vi.mocked(api.getInvestmentTransaction).mockResolvedValue(investmentTransactions[0]);
  vi.mocked(api.createInvestmentTransaction).mockResolvedValue(investmentTransactions[0]);
  vi.mocked(api.updateInvestmentTransaction).mockResolvedValue(undefined);
  vi.mocked(api.deleteInvestmentTransaction).mockResolvedValue(undefined);
  vi.mocked(api.listBudgets).mockResolvedValue(budgets);
  vi.mocked(api.getBudget).mockResolvedValue(budgets[0]);
  vi.mocked(api.createBudget).mockResolvedValue(budgets[0]);
  vi.mocked(api.updateBudget).mockResolvedValue(undefined);
  vi.mocked(api.deleteBudget).mockResolvedValue(undefined);
});

describe("routing", () => {
  it("dashboard page shows each account and the net worth grouped by currency", async () => {
    vi.mocked(api.getAccountBalance).mockImplementation((id: string) =>
      Promise.resolve(
        id === "1"
          ? { account_id: "1", currency: "EUR", movements_balance: "974.01", investments_balance: "1000.00", total_balance: "1974.01" }
          : { account_id: "2", currency: "USD", movements_balance: "500.00", investments_balance: "0.00", total_balance: "500.00" },
      ),
    );
    renderAt("/dashboard");

    expect(await screen.findByText("Bank A")).toBeInTheDocument();
    expect(screen.getByText("Broker B")).toBeInTheDocument();
    // net worth totals per currency (each total also appears on its account row)
    expect(screen.getByText(/net worth/i)).toBeInTheDocument();
    expect((await screen.findAllByText(/1974\.01 EUR/)).length).toBe(2);
    expect(screen.getAllByText(/500\.00 USD/).length).toBe(2);
    expect(api.listAccounts).toHaveBeenCalled();
  });

  it("dashboard page shows the total P&L grouped by currency", async () => {
    vi.mocked(api.listInvestments).mockImplementation((accountId: string) =>
      Promise.resolve(
        accountId === "1"
          ? [
              { ...investment, id: "inv-1", profit_loss: "260.00", currency: "USD" },
              { ...investment, id: "inv-2", name: "EUR ETF", profit_loss: "-50.00", currency: "EUR" },
            ]
          : [{ ...investment, id: "inv-3", profit_loss: "40.00", currency: "USD" }],
      ),
    );
    renderAt("/dashboard");

    expect(await screen.findByText(/total p&l/i)).toBeInTheDocument();
    // USD: 260.00 + 40.00 = 300.00; EUR: -50.00
    expect(screen.getByText(/300\.00 USD/)).toBeInTheDocument();
    expect(screen.getByText(/-50\.00 EUR/)).toBeInTheDocument();
    expect(api.listInvestments).toHaveBeenCalledWith("1");
    expect(api.listInvestments).toHaveBeenCalledWith("2");
  });

  it("main page lists accounts", async () => {
    renderAt("/");
    expect(await screen.findByText("Bank A")).toBeInTheDocument();
    expect(screen.getByText("Broker B")).toBeInTheDocument();
    expect(api.listAccounts).toHaveBeenCalled();
  });

  it("main page shows each account's total balance", async () => {
    renderAt("/");
    expect((await screen.findAllByText(/1974\.01/)).length).toBe(2);
    expect(api.getAccountBalance).toHaveBeenCalledWith("1");
    expect(api.getAccountBalance).toHaveBeenCalledWith("2");
  });

  it("account detail page shows the balance breakdown", async () => {
    renderAt("/accounts/1");
    expect(await screen.findByText(/1974\.01 EUR/)).toBeInTheDocument();
    expect(screen.getByText(/Movements 974\.01/)).toBeInTheDocument();
    expect(screen.getByText(/Investments 1000\.00/)).toBeInTheDocument();
    expect(api.getAccountBalance).toHaveBeenCalledWith("1");
  });

  it("navigates to the new-account page, creates, and returns to the list", async () => {
    renderAt("/");
    fireEvent.click(await screen.findByRole("link", { name: /new account/i }));

    fireEvent.input(await screen.findByLabelText(/name/i), { target: { value: "New Bank" } });
    await tick();
    fireEvent.change(screen.getByLabelText(/currency/i), { target: { value: "USD" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add account/i }));

    await waitFor(() => expect(api.createAccount).toHaveBeenCalled());
    expect(vi.mocked(api.createAccount).mock.calls[0][0].name).toBe("New Bank");
    // back on the list, which reloads
    await waitFor(() => expect(api.listAccounts).toHaveBeenCalledTimes(2));
  });

  it("navigates from account detail to the edit page, updates, and returns", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: "Edit" }));

    const nameInput = await screen.findByLabelText(/name/i);
    fireEvent.input(nameInput, { target: { value: "Renamed Bank" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /save/i }));

    await waitFor(() =>
      expect(api.updateAccount).toHaveBeenCalledWith("1", { name: "Renamed Bank", type: "Bank", currency: "EUR" }),
    );
    // back on the detail page, the account reloads
    await waitFor(() => expect(api.getAccount).toHaveBeenCalledTimes(2));
  });

  it("deletes the account after confirming in the modal and returns to the list", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("button", { name: "Delete" }));

    // confirmation modal appears; nothing deleted yet
    expect(await screen.findByRole("dialog")).toBeInTheDocument();
    expect(api.deleteAccount).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.deleteAccount).toHaveBeenCalledWith("1"));
    // back on the list, which loads
    await waitFor(() => expect(api.listAccounts).toHaveBeenCalledTimes(1));
    expect(await screen.findByText("Bank A")).toBeInTheDocument();
  });

  it("cancelling the delete modal does not delete the account", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("button", { name: "Delete" }));

    fireEvent.click(await screen.findByRole("button", { name: /cancel/i }));

    await waitFor(() => expect(screen.queryByRole("dialog")).not.toBeInTheDocument());
    expect(api.deleteAccount).not.toHaveBeenCalled();
  });

  it("account detail page shows movements via the month browser", async () => {
    renderAt("/accounts/1");

    expect(await screen.findByText(/Salary/)).toBeInTheDocument();
    expect(api.getAccount).toHaveBeenCalledWith("1");
    expect(api.listMovementMonths).toHaveBeenCalledWith("1");
    expect(api.listMovementsByMonth).toHaveBeenCalledWith("1", 2024, 1);
  });

  it("navigates from detail to the new-movement page, creates, and returns", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: /add movement/i }));

    fireEvent.input(await screen.findByLabelText(/description/i), { target: { value: "Groceries" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/amount/i), { target: { value: "25.99" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/category/i), { target: { value: "Food" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add movement/i }));

    await waitFor(() =>
      expect(api.createMovement).toHaveBeenCalledWith("1", { description: "Groceries", value: "25.99", type: "Credit", category: "Food" }),
    );
    // back on the detail page, the month browser reloads
    await waitFor(() => expect(api.listMovementMonths).toHaveBeenCalledTimes(2));
  });

  it("edits a movement from the month browser and returns to the detail page", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: /edit movement/i }));

    await waitFor(() => expect(api.getMovement).toHaveBeenCalledWith("1", "1"));
    const descInput = await screen.findByLabelText(/description/i);
    expect(screen.getByLabelText(/category/i)).toHaveValue("Income");
    fireEvent.input(descInput, { target: { value: "Groceries" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /save/i }));

    await waitFor(() =>
      expect(api.updateMovement).toHaveBeenCalledWith("1", "1", {
        description: "Groceries",
        value: "1000.00",
        type: "Credit",
        category: "Income",
      }),
    );
    // back on the detail page, the month browser reloads
    await waitFor(() => expect(api.listMovementMonths).toHaveBeenCalledTimes(2));
  });

  it("account detail page shows budgets vs actual spending", async () => {
    renderAt("/accounts/1");

    // the only movement is a Credit in "Income", so nothing is spent in "Groceries"
    const row = (await screen.findByText("Groceries")).closest("li")!;
    expect(within(row).getByText(/0\.00 \/ 400\.00/)).toBeInTheDocument();
    expect(within(row).getByText("On track")).toBeInTheDocument();
    expect(api.listBudgets).toHaveBeenCalledWith("1");
  });

  it("navigates from detail to the new-budget page, creates, and returns", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: /add budget/i }));

    fireEvent.input(await screen.findByLabelText(/category/i), { target: { value: "Rent" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/^month$/i), { target: { value: "2025-06" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/amount/i), { target: { value: "1200.00" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add budget/i }));

    await waitFor(() =>
      expect(api.createBudget).toHaveBeenCalledWith("1", { category: "Rent", year: 2025, month: 6, amount: "1200.00" }),
    );
    // back on the detail page, the budgets are reloaded
    await waitFor(() => expect(api.listBudgets).toHaveBeenCalledTimes(2));
  });

  it("edits a budget from the overview and returns to the detail page", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: /edit budget groceries/i }));

    await waitFor(() => expect(api.getBudget).toHaveBeenCalledWith("1", "b-1"));
    const amountInput = await screen.findByLabelText(/amount/i);
    expect(amountInput).toHaveValue(400);
    fireEvent.input(amountInput, { target: { value: "500.00" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /save/i }));

    await waitFor(() =>
      expect(api.updateBudget).toHaveBeenCalledWith("1", "b-1", {
        category: "Groceries",
        year: currentYear,
        month: currentMonth,
        amount: "500.00",
      }),
    );
    // back on the detail page, the budgets are reloaded
    await waitFor(() => expect(api.listBudgets).toHaveBeenCalledTimes(2));
  });

  it("deletes a movement after confirming in the modal and reloads the month", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("button", { name: /delete movement/i }));

    expect(await screen.findByRole("dialog")).toBeInTheDocument();
    expect(api.deleteMovement).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.deleteMovement).toHaveBeenCalledWith("1", "1"));
    // the month's movements are reloaded after the delete (the monthly summary
    // and the budget overview also fetch the month once each on mount)
    await waitFor(() => expect(api.listMovementsByMonth).toHaveBeenCalledTimes(4));
  });

  it("exports the account movements to CSV when clicking Export CSV", async () => {
    vi.stubGlobal("URL", Object.assign(URL, {
      createObjectURL: vi.fn(() => "blob:mock"),
      revokeObjectURL: vi.fn(),
    }));
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("button", { name: /export csv/i }));

    await waitFor(() => expect(api.listMovements).toHaveBeenCalledWith("1"));
    await waitFor(() => expect(URL.createObjectURL).toHaveBeenCalled());
    vi.unstubAllGlobals();
  });

  it("account detail page shows the monthly spending summary", async () => {
    vi.mocked(api.listMovementMonths).mockResolvedValue([
      { year: 2024, month: 1 },
      { year: 2023, month: 12 },
    ]);
    vi.mocked(api.listMovementsByMonth).mockImplementation((_id: string, y: number, m: number) =>
      Promise.resolve(
        y === 2024 && m === 1
          ? [
              { id: "1", account_id: "1", description: "Salary", value: "1000.00", type: "Credit", date: "2024-01-02T03:04:05Z", category: "Income" },
              { id: "2", account_id: "1", description: "Groceries", value: "25.99", type: "Debit", date: "2024-01-03T03:04:05Z", category: "Food" },
            ]
          : [{ id: "3", account_id: "1", description: "Rent", value: "800.00", type: "Debit", date: "2023-12-01T03:04:05Z", category: "" }],
      ),
    );
    renderAt("/accounts/1");

    // 2024-01: in 1000.00, out 25.99 -> net 974.01; 2023-12: out 800.00 -> net -800.00
    expect(await screen.findByText(/net 974\.01/)).toBeInTheDocument();
    expect(screen.getByText(/net -800\.00/)).toBeInTheDocument();
  });

  it("account detail page also lists investments", async () => {
    renderAt("/accounts/1");

    expect(await screen.findByText("Vanguard ETF")).toBeInTheDocument();
    expect(api.listInvestments).toHaveBeenCalledWith("1");
  });

  it("navigates from detail to the new-investment page, creates, and returns", async () => {
    renderAt("/accounts/1");
    fireEvent.click(await screen.findByRole("link", { name: /new investment/i }));

    fireEvent.input(await screen.findByLabelText(/name/i), { target: { value: "New ETF" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add investment/i }));

    await waitFor(() => expect(api.createInvestment).toHaveBeenCalledWith("1", { name: "New ETF", type: "ETF", currency: "USD" }));
    // back on the detail page, investments reloaded
    await waitFor(() => expect(api.listInvestments).toHaveBeenCalledTimes(2));
  });

  it("investment detail page shows its transactions", async () => {
    renderAt("/accounts/1/investments/inv-1");

    expect(await screen.findByText(/Initial Buy/)).toBeInTheDocument();
    expect(api.getInvestment).toHaveBeenCalledWith("1", "inv-1");
    expect(api.listInvestmentTransactions).toHaveBeenCalledWith("1", "inv-1");
  });

  it("exports the investment transactions to CSV when clicking Export CSV", async () => {
    vi.stubGlobal("URL", Object.assign(URL, {
      createObjectURL: vi.fn(() => "blob:mock"),
      revokeObjectURL: vi.fn(),
    }));
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("button", { name: /export csv/i }));

    await waitFor(() => expect(api.listInvestmentTransactions).toHaveBeenCalledWith("1", "inv-1"));
    await waitFor(() => expect(URL.createObjectURL).toHaveBeenCalled());
    vi.unstubAllGlobals();
  });

  it("investment detail page shows the P&L next to the current value", async () => {
    renderAt("/accounts/1/investments/inv-1");

    expect(await screen.findByText(/Current value: 760\.00/)).toBeInTheDocument();
    const pnl = await screen.findByText(/P&L: 260\.00/);
    expect(pnl).toBeInTheDocument();
    expect(pnl).toHaveClass("text-green-600");
  });

  it("color-codes transaction type pills: Buy/Deposit green, Sell/Withdraw red", async () => {
    vi.mocked(api.listInvestmentTransactions).mockResolvedValue([
      { id: "tx-1", investment_id: "inv-1", type: "Buy", amount: "0.00", quantity: "10.00", price: "100.00", date: "2024-01-02T03:04:05Z", description: "Buy tx" },
      { id: "tx-2", investment_id: "inv-1", type: "Sell", amount: "0.00", quantity: "5.00", price: "110.00", date: "2024-01-03T03:04:05Z", description: "Sell tx" },
      { id: "tx-3", investment_id: "inv-1", type: "Deposit", amount: "500.00", quantity: "0.00", price: "0.00", date: "2024-01-04T03:04:05Z", description: "Deposit tx" },
      { id: "tx-4", investment_id: "inv-1", type: "Withdraw", amount: "200.00", quantity: "0.00", price: "0.00", date: "2024-01-05T03:04:05Z", description: "Withdraw tx" },
    ]);
    renderAt("/accounts/1/investments/inv-1");

    expect(await screen.findByText("Buy")).toHaveClass("badge-green");
    expect(screen.getByText("Sell")).toHaveClass("badge-red");
    expect(screen.getByText("Deposit")).toHaveClass("badge-green");
    expect(screen.getByText("Withdraw")).toHaveClass("badge-red");
  });

  it("navigates from investment detail to the new-transaction page, creates, and returns", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("link", { name: /add transaction/i }));

    fireEvent.change(await screen.findByLabelText(/transaction type/i), { target: { value: "Deposit" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/amount/i), { target: { value: "500.00" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/description/i), { target: { value: "Deposit" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add transaction/i }));

    await waitFor(() =>
      expect(api.createInvestmentTransaction).toHaveBeenCalledWith("1", "inv-1", {
        type: "Deposit",
        amount: "500.00",
        quantity: "",
        price: "",
        description: "Deposit",
      }),
    );
    // back on the investment detail page, transactions reloaded
    await waitFor(() => expect(api.listInvestmentTransactions).toHaveBeenCalledTimes(2));
  });

  it("edits an investment from its detail page and returns", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("link", { name: "Edit investment" }));

    await waitFor(() => expect(api.getInvestment).toHaveBeenCalledWith("1", "inv-1"));
    const nameInput = await screen.findByLabelText(/name/i);
    fireEvent.input(nameInput, { target: { value: "VWCE" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /save/i }));

    await waitFor(() =>
      expect(api.updateInvestment).toHaveBeenCalledWith("1", "inv-1", { name: "VWCE", type: "ETF", currency: "USD" }),
    );
    // back on the investment detail page, which reloads
    await waitFor(() => expect(api.listInvestmentTransactions).toHaveBeenCalledTimes(2));
  });

  it("deletes an investment after confirming in the modal and returns to the account", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("button", { name: "Delete investment" }));

    expect(await screen.findByRole("dialog")).toBeInTheDocument();
    expect(api.deleteInvestment).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.deleteInvestment).toHaveBeenCalledWith("1", "inv-1"));
    // back on the account detail page, investments reloaded
    await waitFor(() => expect(api.listInvestments).toHaveBeenCalledTimes(1));
    expect(await screen.findByText("Bank A")).toBeInTheDocument();
  });

  it("edits a transaction from the investment detail page and returns", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("link", { name: /edit transaction/i }));

    await waitFor(() => expect(api.getInvestmentTransaction).toHaveBeenCalledWith("1", "inv-1", "tx-1"));
    const descInput = await screen.findByLabelText(/description/i);
    fireEvent.input(descInput, { target: { value: "Updated buy" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /save/i }));

    await waitFor(() =>
      expect(api.updateInvestmentTransaction).toHaveBeenCalledWith("1", "inv-1", "tx-1", {
        type: "Buy",
        amount: "1000.00",
        quantity: "10.00",
        price: "100.00",
        description: "Updated buy",
      }),
    );
    // back on the investment detail page, transactions reloaded
    await waitFor(() => expect(api.listInvestmentTransactions).toHaveBeenCalledTimes(2));
  });

  it("deletes a transaction after confirming in the modal and reloads the list", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("button", { name: /delete transaction/i }));

    expect(await screen.findByRole("dialog")).toBeInTheDocument();
    expect(api.deleteInvestmentTransaction).not.toHaveBeenCalled();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.deleteInvestmentTransaction).toHaveBeenCalledWith("1", "inv-1", "tx-1"));
    await waitFor(() => expect(api.listInvestmentTransactions).toHaveBeenCalledTimes(2));
  });

  it("moves an investment to another account via the move dialog", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("button", { name: /move/i }));

    const dialog = await screen.findByRole("dialog");
    const select = within(dialog).getByLabelText(/target account/i);
    fireEvent.change(select, { target: { value: "2" } });
    await tick();
    fireEvent.click(within(dialog).getByRole("button", { name: /confirm/i }));

    await waitFor(() => expect(api.updateInvestment).toHaveBeenCalledWith("1", "inv-1", { account_id: "2" }));
    // navigated to the target account's detail page
    await waitFor(() => expect(api.getAccount).toHaveBeenCalledWith("2"));
  });

  it("computes the amount from quantity and price for buy/sell transactions", async () => {
    renderAt("/accounts/1/investments/inv-1");
    fireEvent.click(await screen.findByRole("link", { name: /add transaction/i }));

    fireEvent.change(await screen.findByLabelText(/transaction type/i), { target: { value: "Buy" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/quantity/i), { target: { value: "10" } });
    await tick();
    fireEvent.input(screen.getByLabelText(/price/i), { target: { value: "100.00" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /add transaction/i }));

    await waitFor(() =>
      expect(api.createInvestmentTransaction).toHaveBeenCalledWith("1", "inv-1", {
        type: "Buy",
        amount: "1000.00",
        quantity: "10",
        price: "100.00",
        description: "",
      }),
    );
  });
});

describe("auth", () => {
  it("redirects to the login page when there is no token", async () => {
    api.clearToken();
    renderAt("/");

    expect(await screen.findByRole("heading", { name: /log in/i })).toBeInTheDocument();
    expect(api.listAccounts).not.toHaveBeenCalled();
  });

  it("logs in via the login page and lands on the accounts list", async () => {
    api.clearToken();
    vi.mocked(api.login).mockImplementation(async () => {
      api.setToken("fresh-token");
    });
    renderAt("/login");

    fireEvent.input(await screen.findByLabelText(/email/i), { target: { value: "pedro@example.com" } });
    fireEvent.input(screen.getByLabelText(/password/i), { target: { value: "secret" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /log in/i }));

    await waitFor(() => expect(api.login).toHaveBeenCalledWith("pedro@example.com", "secret"));
    expect(await screen.findByText("Bank A")).toBeInTheDocument();
  });

  it("shows an error when login fails", async () => {
    api.clearToken();
    vi.mocked(api.login).mockRejectedValue(new api.ApiError(401, "invalid email or password"));
    renderAt("/login");

    fireEvent.input(await screen.findByLabelText(/email/i), { target: { value: "pedro@example.com" } });
    fireEvent.input(screen.getByLabelText(/password/i), { target: { value: "wrong" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /log in/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent("invalid email or password");
  });

  it("registers via the register page and goes to the login page", async () => {
    api.clearToken();
    vi.mocked(api.register).mockResolvedValue({ id: "9", email: "new@example.com" });
    renderAt("/register");

    fireEvent.input(await screen.findByLabelText(/email/i), { target: { value: "new@example.com" } });
    fireEvent.input(screen.getByLabelText(/password/i), { target: { value: "secret" } });
    await tick();
    fireEvent.click(screen.getByRole("button", { name: /register/i }));

    await waitFor(() => expect(api.register).toHaveBeenCalledWith("new@example.com", "secret"));
    expect(await screen.findByRole("heading", { name: /log in/i })).toBeInTheDocument();
  });

  it("logs out from the NavBar and returns to the login page", async () => {
    // renderAt mounts only the router; the NavBar lives in the App layout, so
    // mount both to exercise the logout link
    const Router = createRouter({ routes, history: memoryHistory("/") });
    render(() => (
      <>
        <NavBar />
        <Router />
      </>
    ));
    expect(await screen.findByText("Bank A")).toBeInTheDocument();

    fireEvent.click(await screen.findByRole("link", { name: /log out/i }));

    expect(api.getToken()).toBeNull();
    expect(await screen.findByRole("heading", { name: /log in/i })).toBeInTheDocument();
  });
});
