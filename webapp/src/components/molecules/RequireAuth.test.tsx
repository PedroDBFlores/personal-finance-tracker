import { describe, it, expect, beforeEach } from "vitest";
import { render, screen } from "@solidjs/testing-library";
import { createRouter, memoryHistory } from "@solidjs/router";
import { RequireAuth } from "./RequireAuth";
import { clearToken, setToken } from "../../api";

const routes = [
  { path: "/login", component: () => <div>Login page</div> },
  {
    path: "/",
    component: () => (
      <RequireAuth>
        <div>Secret content</div>
      </RequireAuth>
    ),
  },
];

function renderAt(path: string) {
  const Router = createRouter({ routes, history: memoryHistory(path) });
  return render(() => <Router />);
}

beforeEach(() => {
  clearToken();
});

describe("RequireAuth", () => {
  it("renders its children when there is a token", async () => {
    setToken("jwt-token");
    renderAt("/");

    expect(await screen.findByText("Secret content")).toBeInTheDocument();
  });

  it("redirects to /login when there is no token", async () => {
    renderAt("/");

    expect(await screen.findByText("Login page")).toBeInTheDocument();
    expect(screen.queryByText("Secret content")).toBeNull();
  });
});
