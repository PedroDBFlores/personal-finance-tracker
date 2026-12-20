import { describe, it, expect, beforeEach, vi } from "vitest";
import { render, screen, fireEvent } from "@solidjs/testing-library";
import { NavBar } from "./NavBar";
import { clearToken, getToken, setToken } from "../../api";

beforeEach(() => {
  document.documentElement.classList.remove("dark");
  localStorage.clear();
  clearToken();
  window.matchMedia = vi.fn().mockReturnValue({ matches: false }) as unknown as typeof window.matchMedia;
});

describe("NavBar", () => {
  it("shows the app name on the left linking home, on an orange bar", () => {
    const { container } = render(() => <NavBar />);
    const header = container.querySelector("header");
    expect(header).not.toBeNull();
    expect(header!.className).toContain("bg-brand-500");
    const brand = screen.getByRole("link", { name: /personal finance tracker/i });
    expect(brand).toHaveAttribute("href", "/");
    expect(brand.className).toContain("text-white");
  });

  it("toggles dark mode on the root element when clicking the theme toggle", () => {
    render(() => <NavBar />);
    const toggle = screen.getByRole("button", { name: /dark mode/i });
    expect(document.documentElement.classList.contains("dark")).toBe(false);
    fireEvent.click(toggle);
    expect(document.documentElement.classList.contains("dark")).toBe(true);
    expect(localStorage.getItem("theme")).toBe("dark");
    fireEvent.click(toggle);
    expect(document.documentElement.classList.contains("dark")).toBe(false);
  });

  it("shows a logout link when authenticated and clears the token on click", () => {
    setToken("jwt-token");
    render(() => <NavBar />);

    const logout = screen.getByRole("link", { name: /log out/i });
    expect(logout).toHaveAttribute("href", "/login");
    fireEvent.click(logout);
    expect(getToken()).toBeNull();
  });

  it("hides the logout link when there is no token", () => {
    render(() => <NavBar />);

    expect(screen.queryByRole("link", { name: /log out/i })).toBeNull();
  });
});
