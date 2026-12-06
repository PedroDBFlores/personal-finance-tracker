import type { Movement } from "./api";
import { listMovements } from "./api";

function escapeField(value: string): string {
  if (/[",\n]/.test(value)) {
    return `"${value.replace(/"/g, '""')}"`;
  }
  return value;
}

export function movementsToCsv(movements: Movement[]): string {
  const header = "date,description,type,value";
  const rows = movements.map((m) =>
    [m.date, m.description, m.type, m.value].map(escapeField).join(","),
  );
  return [header, ...rows].join("\n");
}

// Fetches all movements of the account and triggers a CSV file download.
export async function exportMovementsCsv(accountId: string, accountName: string): Promise<void> {
  const movements = await listMovements(accountId);
  const blob = new Blob([movementsToCsv(movements)], { type: "text/csv;charset=utf-8" });
  const url = URL.createObjectURL(blob);
  const a = document.createElement("a");
  a.href = url;
  a.download = `${accountName}-movements.csv`;
  a.click();
  URL.revokeObjectURL(url);
}
