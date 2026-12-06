import { describe, it, expect } from "vitest";
import { parseCents, formatCents, sumCents } from "./money";

describe("parseCents", () => {
  it("parses a decimal string into minor units", () => {
    expect(parseCents("1000.00")).toBe(100000);
    expect(parseCents("25.99")).toBe(2599);
    expect(parseCents("0.05")).toBe(5);
  });
});

describe("formatCents", () => {
  it("formats minor units as a decimal string", () => {
    expect(formatCents(100000)).toBe("1000.00");
    expect(formatCents(-2599)).toBe("-25.99");
    expect(formatCents(974.01 * 100)).toBe("974.01");
  });
});

describe("sumCents", () => {
  it("sums a list of decimal strings into cents", () => {
    expect(sumCents(["1000.00", "25.99", "-800.00"])).toBe(22599);
    expect(sumCents([])).toBe(0);
  });
});
