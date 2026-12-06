// Decimal-string money helpers. Values cross the wire as decimal strings
// ("25.99"); sums are computed in minor units (cents) to avoid float errors.

export function parseCents(value: string): number {
  return Math.round(parseFloat(value) * 100);
}

export function formatCents(cents: number): string {
  return (cents / 100).toFixed(2);
}

export function sumCents(values: string[]): number {
  return values.reduce((acc, v) => acc + parseCents(v), 0);
}
