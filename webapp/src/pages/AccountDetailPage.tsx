import { createSignal, For, Show } from "solid-js";
import { useNavigate, useParams } from "@solidjs/router";
import type { Account, AccountBalance, Investment } from "../api";
import { deleteAccount, getAccount, getAccountBalance, listInvestments } from "../api";
import { exportMovementsCsv } from "../csv";
import { RouterLink } from "../components/atoms/RouterLink";
import { Badge } from "../components/atoms/Badge";
import { EmptyState } from "../components/atoms/EmptyState";
import { Loading } from "../components/atoms/Loading";
import { ConfirmDialog } from "../components/molecules/ConfirmDialog";
import { ListRow } from "../components/molecules/ListRow";
import { PageHeader } from "../components/molecules/PageHeader";
import { MonthlySpendingSummary } from "../components/organisms/MonthlySpendingSummary";
import { MovementMonthBrowser } from "../components/organisms/MovementMonthBrowser";
import { BudgetOverview } from "../components/organisms/BudgetOverview";

export default function AccountDetailPage() {
  const params = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [account, setAccount] = createSignal<Account | null>(null);
  const [balance, setBalance] = createSignal<AccountBalance | null>(null);
  const [investments, setInvestments] = createSignal<Investment[] | null>(null);
  const [error, setError] = createSignal<string | null>(null);
  const [confirmOpen, setConfirmOpen] = createSignal(false);
  const [deleting, setDeleting] = createSignal(false);

  // the component body runs once on mount
  void (async () => {
    const id = params.id;
    if (!id) return;
    try {
      const [a, b, invs] = await Promise.all([getAccount(id), getAccountBalance(id), listInvestments(id)]);
      setAccount(a);
      setBalance(b);
      setInvestments(invs);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function confirmDelete() {
    const id = params.id;
    if (!id) return;
    setDeleting(true);
    try {
      await deleteAccount(id);
      navigate("/");
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
      setDeleting(false);
      setConfirmOpen(false);
    }
  }

  return (
    <div>
      <PageHeader
        title={account() ? account()!.name : "Account"}
        action={{ to: `/accounts/${params.id}/movements/new`, label: "Add movement" }}
      />
      <Show when={account()}>
        <div class="flex gap-2 mb-4 items-center">
          <Badge>{account()!.type}</Badge>
          <Badge tone="purple">{account()!.currency}</Badge>
          <RouterLink to={`/accounts/${params.id}/edit`} class="btn-secondary ml-auto">
            Edit
          </RouterLink>
          <button type="button" class="btn-danger" onClick={() => setConfirmOpen(true)}>
            Delete
          </button>
        </div>
      </Show>
      <ConfirmDialog
        open={confirmOpen()}
        title="Delete account"
        message={`Delete ${account()?.name ?? "this account"}? This cannot be undone.`}
        confirmLabel="Confirm"
        busy={deleting()}
        onConfirm={confirmDelete}
        onCancel={() => setConfirmOpen(false)}
      />
      <Show when={balance()}>
        {(b) => (
          <div class="mb-4">
            <p class="text-2xl font-semibold">
              {b().total_balance} {b().currency}
            </p>
            <p class="text-sm text-gray-500 dark:text-gray-400">
              Movements {b().movements_balance} · Investments {b().investments_balance}
            </p>
          </div>
        )}
      </Show>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <div class="flex flex-col gap-2">
        <div class="flex justify-between items-center">
          <h3 class="text-lg font-semibold">Movements</h3>
          <button
            type="button"
            class="btn-secondary"
            onClick={() => void exportMovementsCsv(params.id, account()?.name ?? "account")}
          >
            Export CSV
          </button>
        </div>
        <MonthlySpendingSummary accountId={params.id} />
        <MovementMonthBrowser accountId={params.id} />
        <div class="mt-4">
          <BudgetOverview accountId={params.id} />
        </div>
        <RouterLink to="/" class="link-muted self-start">
          Back to accounts
        </RouterLink>
      </div>
      <div class="flex flex-col gap-2 mt-6">
        <div class="flex justify-between items-center">
          <h3 class="text-lg font-semibold">Investments</h3>
          <RouterLink to={`/accounts/${params.id}/investments/new`} class="btn-primary">
            New investment
          </RouterLink>
        </div>
        <Show when={investments()} fallback={<Loading label="Loading investments..." />}>
          {(list) => (
            <Show when={list().length > 0} fallback={<EmptyState>No investments yet</EmptyState>}>
              <ul class="flex flex-col gap-2">
                <For each={list()}>
                  {(inv) => (
                    <ListRow
                      left={
                        <RouterLink to={`/accounts/${params.id}/investments/${inv.id}`} class="link font-medium">
                          {inv.name}
                        </RouterLink>
                      }
                      right={
                        <>
                          <Badge>{inv.type}</Badge>
                          <span>{inv.current_value}</span>
                        </>
                      }
                    />
                  )}
                </For>
              </ul>
            </Show>
          )}
        </Show>
      </div>
    </div>
  );
}
