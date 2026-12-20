import type { JSX } from "@solidjs/web";
import { useNavigate } from "@solidjs/router";
import { getToken, setUnauthorizedHandler } from "../../api";

// Route guard for the protected pages: without a token it sends the user to
// /login; with one it renders the page and wires the 401 handler so an expired
// token mid-session also lands on /login.
export function RequireAuth(props: { children?: JSX.Element }) {
  const navigate = useNavigate();
  if (!getToken()) {
    // defer: the component body runs during the router's initial render
    queueMicrotask(() => navigate("/login", { replace: true }));
    return null;
  }
  setUnauthorizedHandler(() => navigate("/login", { replace: true }));
  return <>{props.children}</>;
}
