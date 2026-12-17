import { createRouter } from "@solidjs/router";
import type { RouteDefinition } from "@solidjs/router";
import { NavBar } from "./components/molecules/NavBar";
import AccountsPage from "./pages/AccountsPage";
import DashboardPage from "./pages/DashboardPage";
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

// The route table is exported separately so tests can mount it with a
// memory history via createRouter({ routes, history: memoryHistory(path) }).
export const routes: RouteDefinition[] = [
  { path: "/", component: AccountsPage },
  { path: "/dashboard", component: DashboardPage },
  { path: "/accounts/new", component: NewAccountPage },
  { path: "/accounts/:id", component: AccountDetailPage },
  { path: "/accounts/:id/edit", component: EditAccountPage },
  { path: "/accounts/:id/movements/new", component: NewMovementPage },
  { path: "/accounts/:id/movements/:movementId/edit", component: EditMovementPage },
  { path: "/accounts/:id/investments/new", component: NewInvestmentPage },
  { path: "/accounts/:id/investments/:investmentId", component: InvestmentDetailPage },
  { path: "/accounts/:id/investments/:investmentId/edit", component: EditInvestmentPage },
  { path: "/accounts/:id/investments/:investmentId/transactions/new", component: NewInvestmentTransactionPage },
  {
    path: "/accounts/:id/investments/:investmentId/transactions/:transactionId/edit",
    component: EditInvestmentTransactionPage,
  },
  { path: "/accounts/:id/budgets/new", component: NewBudgetPage },
  { path: "/accounts/:id/budgets/:budgetId/edit", component: EditBudgetPage },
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
