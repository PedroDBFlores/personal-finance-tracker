import { createSignal, For, Show } from "solid-js";
import type { Account, AccountBalance, Investment } from "../api";
import { getAccountBalance, listAccounts, listInvestments } from "../api";
import { formatCents, parseCents, sumCents } from "../money";
import { EmptyState } from "../components/atoms/EmptyState";
import { Loading } from "../components/atoms/Loading";
import { RouterLink } from "../components/atoms/RouterLink";
import { ListRow } from "../components/molecules/ListRow";
import { PageHeader } from "../components/molecules/PageHeader";

type AccountWithBalance = { account: Account; balance: AccountBalance };

export default function DashboardPage() {
  const [rows, setRows] = createSignal<AccountWithBalance[] | null>(null);
  const [investments, setInvestments] = createSignal<Investment[]>([]);
  const [error, setError] = createSignal<string | null>(null);

  // the component body runs once on mount
  void (async () => {
    try {
      const accounts = await listAccounts();
      const balances = await Promise.all(accounts.map((a) => getAccountBalance(a.id)));
      const invs = await Promise.all(accounts.map((a) => listInvestments(a.id)));
      setRows(accounts.map((account, i) => ({ account, balance: balances[i] })));
      setInvestments(invs.flat());
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  // net worth per currency (accounts can hold different currencies)
  const netWorth = () => {
    const totals = new Map<string, number>();
    for (const row of rows() ?? []) {
      totals.set(row.balance.currency, (totals.get(row.balance.currency) ?? 0) + sumCents([row.balance.total_balance]));
    }
    return [...totals.entries()].map(([currency, cents]) => ({ currency, total: formatCents(cents) }));
  };

  // total P&L per currency, aggregated from each investment's profit/loss
  const totalPL = () => {
    const totals = new Map<string, number>();
    for (const inv of investments()) {
      totals.set(inv.currency, (totals.get(inv.currency) ?? 0) + parseCents(inv.profit_loss));
    }
    return [...totals.entries()].map(([currency, cents]) => ({ currency, cents, total: formatCents(cents) }));
  };

  return (
    <div>
      <PageHeader title="Dashboard" />
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={rows()} fallback={<Loading label="Loading dashboard..." />}>
        {(list) => (
          <Show when={list().length > 0} fallback={<EmptyState>No accounts yet</EmptyState>}>
            <div class="flex flex-col gap-2 mb-6">
              <h3 class="text-lg font-semibold">Net worth</h3>
              <ul class="flex flex-col gap-2">
                <For each={netWorth()}>
                  {(nw) => (
                    <ListRow
                      left={<span class="font-medium">{nw.currency}</span>}
                      right={<span class="font-semibold">{nw.total} {nw.currency}</span>}
                    />
                  )}
                </For>
              </ul>
            </div>
            <Show when={totalPL().length > 0}>
              <div class="flex flex-col gap-2 mb-6">
                <h3 class="text-lg font-semibold">Total P&amp;L</h3>
                <ul class="flex flex-col gap-2">
                  <For each={totalPL()}>
                    {(pl) => (
                      <ListRow
                        left={<span class="font-medium">{pl.currency}</span>}
                        right={
                          <span class={`font-semibold ${pl.cents >= 0 ? "text-green-600" : "text-red-600"}`}>
                            {pl.total} {pl.currency}
                          </span>
                        }
                      />
                    )}
                  </For>
                </ul>
              </div>
            </Show>
            <div class="flex flex-col gap-2">
              <h3 class="text-lg font-semibold">Accounts</h3>
              <ul class="flex flex-col gap-2">
                <For each={list()}>
                  {(row) => (
                    <ListRow
                      left={
                        <RouterLink to={`/accounts/${row.account.id}`} class="link font-medium">
                          {row.account.name}
                        </RouterLink>
                      }
                      right={
                        <span>
                          {row.balance.total_balance} {row.balance.currency}
                        </span>
                      }
                    />
                  )}
                </For>
              </ul>
            </div>
          </Show>
        )}
      </Show>
    </div>
  );
}
