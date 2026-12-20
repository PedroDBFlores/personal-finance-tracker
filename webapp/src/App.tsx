import { createRouter } from "@solidjs/router";
import type { RouteDefinition } from "@solidjs/router";
import type { Component } from "solid-js";
import { Dynamic } from "@solidjs/web";
import { NavBar } from "./components/molecules/NavBar";
import { RequireAuth } from "./components/molecules/RequireAuth";
import AccountsPage from "./pages/AccountsPage";
import DashboardPage from "./pages/DashboardPage";
import LoginPage from "./pages/LoginPage";
import RegisterPage from "./pages/RegisterPage";
import NewAccountPage from "./pages/NewAccountPage";
import EditAccountPage from "./pages/EditAccountPage";
import AccountDetailPage from "./pages/AccountDetailPage";
import NewMovementPage from "./pages/NewMovementPage";
import EditMovementPage from "./pages/EditMovementPage";
import NewInvestmentPage from "./pages/NewInvestmentPage";
import EditInvestmentPage from "./pages/EditInvestmentPage";
import InvestmentDetailPage from "./pages/InvestmentDetailPage";
import NewInvestmentTransactionPage from "./pages/NewInvestmentTransactionPage";
import EditInvestmentTransactionPage from "./pages/EditInvestmentTransactionPage";
import NewBudgetPage from "./pages/NewBudgetPage";
import EditBudgetPage from "./pages/EditBudgetPage";

// Wraps a page so it only renders for authenticated users; everyone else is
// redirected to /login by the guard.
function withAuth(component: Component) {
  return () => (
    <RequireAuth>
      <Dynamic component={component} />
    </RequireAuth>
  );
}

// The route table is exported separately so tests can mount it with a
// memory history via createRouter({ routes, history: memoryHistory(path) }).
// /login and /register are public; everything else requires a token.
export const routes: RouteDefinition[] = [
  { path: "/login", component: LoginPage },
  { path: "/register", component: RegisterPage },
  { path: "/", component: withAuth(AccountsPage) },
  { path: "/dashboard", component: withAuth(DashboardPage) },
  { path: "/accounts/new", component: withAuth(NewAccountPage) },
  { path: "/accounts/:id", component: withAuth(AccountDetailPage) },
  { path: "/accounts/:id/edit", component: withAuth(EditAccountPage) },
  { path: "/accounts/:id/movements/new", component: withAuth(NewMovementPage) },
  { path: "/accounts/:id/movements/:movementId/edit", component: withAuth(EditMovementPage) },
  { path: "/accounts/:id/investments/new", component: withAuth(NewInvestmentPage) },
  { path: "/accounts/:id/investments/:investmentId", component: withAuth(InvestmentDetailPage) },
  { path: "/accounts/:id/investments/:investmentId/edit", component: withAuth(EditInvestmentPage) },
  { path: "/accounts/:id/investments/:investmentId/transactions/new", component: withAuth(NewInvestmentTransactionPage) },
  {
    path: "/accounts/:id/investments/:investmentId/transactions/:transactionId/edit",
    component: withAuth(EditInvestmentTransactionPage),
  },
  { path: "/accounts/:id/budgets/new", component: withAuth(NewBudgetPage) },
  { path: "/accounts/:id/budgets/:budgetId/edit", component: withAuth(EditBudgetPage) },
];

export function AppRoutes() {
  const Router = createRouter({ routes });
  return <Router />;
}

export default function App() {
  return (
    <div>
      <NavBar />
      <main class="max-w mx-auto px-4 py-8">
        <AppRoutes />
      </main>
    </div>
  );
}
