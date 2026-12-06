import { describe, it, expect, beforeEach, vi } from "vitest";
import { initTheme, toggleTheme } from "./theme";

beforeEach(() => {
  document.documentElement.classList.remove("dark");
  localStorage.clear();
});

describe("theme", () => {
  it("initTheme defaults to dark when the OS prefers dark", () => {
    vi.stubGlobal("matchMedia", undefined);
    window.matchMedia = vi.fn().mockReturnValue({ matches: true }) as unknown as typeof window.matchMedia;
    initTheme();
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(localStorage.getItem("theme")).toBe("dark");
  });

  it("initTheme defaults to light when the OS prefers light", () => {
    window.matchMedia = vi.fn().mockReturnValue({ matches: false }) as unknown as typeof window.matchMedia;
    initTheme();
    expect(document.documentElement.classList.contains("dark")).toBe(false);
  });

  it("initTheme prefers the saved choice over the OS setting", () => {
    localStorage.setItem("theme", "dark");
    window.matchMedia = vi.fn().mockReturnValue({ matches: false }) as unknown as typeof window.matchMedia;
    initTheme();
    expect(document.documentElement.classList.contains("dark")).toBe(true);
  });

  it("toggleTheme flips the class and persists the choice", () => {
    window.matchMedia = vi.fn().mockReturnValue({ matches: false }) as unknown as typeof window.matchMedia;
    initTheme();
    expect(toggleTheme()).toBe(true);
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(localStorage.getItem("theme")).toBe("dark");
    expect(toggleTheme()).toBe(false);
    expect(document.documentElement.classList.contains("dark")).toBe(false);
    expect(localStorage.getItem("theme")).toBe("light");
  });
});
