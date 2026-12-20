import { describe, it, expect } from "vitest";
import { movementsToCsv, investmentTransactionsToCsv } from "./csv";
import type { InvestmentTransaction, Movement } from "./api";

const movements: Movement[] = [
  { id: "1", account_id: "1", description: "Salary", value: "1000.00", type: "Credit", date: "2024-01-02T03:04:05Z", category: "Income" },
  { id: "2", account_id: "1", description: 'Groceries "organic"', value: "25.99", type: "Debit", date: "2024-01-03T10:00:00Z", category: "" },
];

describe("movementsToCsv", () => {
  it("renders a header row and one row per movement", () => {
    const csv = movementsToCsv(movements);
    const lines = csv.split("\n");
    expect(lines[0]).toBe("date,description,type,value");
    expect(lines).toHaveLength(3);
    expect(lines[1]).toContain("Salary");
    expect(lines[1]).toContain("1000.00");
    expect(lines[1]).toContain("Credit");
  });

  it("escapes quotes and commas in the description", () => {
    const csv = movementsToCsv(movements);
    expect(csv).toContain('"Groceries ""organic"""');
  });

  it("returns only the header for an empty list", () => {
    expect(movementsToCsv([])).toBe("date,description,type,value");
  });
});

const transactions: InvestmentTransaction[] = [
  { id: "tx-1", investment_id: "inv-1", type: "Buy", amount: "1000.00", quantity: "10.00", price: "100.00", date: "2024-01-02T03:04:05Z", description: "Initial Buy" },
  { id: "tx-2", investment_id: "inv-1", type: "Sell", amount: "550.00", quantity: "5.00", price: "110.00", date: "2024-01-03T10:00:00Z", description: 'Trim "winner"' },
];

describe("investmentTransactionsToCsv", () => {
  it("renders a header row and one row per transaction", () => {
    const csv = investmentTransactionsToCsv(transactions);
    const lines = csv.split("\n");
    expect(lines[0]).toBe("date,description,type,quantity,price,amount");
    expect(lines).toHaveLength(3);
    expect(lines[1]).toContain("Initial Buy");
    expect(lines[1]).toContain("Buy");
    expect(lines[1]).toContain("10.00");
    expect(lines[1]).toContain("100.00");
    expect(lines[1]).toContain("1000.00");
  });

  it("escapes quotes and commas in the description", () => {
    const csv = investmentTransactionsToCsv(transactions);
    expect(csv).toContain('"Trim ""winner"""');
  });

  it("returns only the header for an empty list", () => {
    expect(investmentTransactionsToCsv([])).toBe("date,description,type,quantity,price,amount");
  });
});
