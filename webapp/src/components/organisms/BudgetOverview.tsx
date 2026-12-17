import { createSignal, For, Show } from "solid-js";
import type { Budget, Movement } from "../../api";
import { deleteBudget, listBudgets, listMovementsByMonth } from "../../api";
import { formatCents, sumCents } from "../../money";
import { Badge } from "../atoms/Badge";
import { EmptyState } from "../atoms/EmptyState";
import { Loading } from "../atoms/Loading";
import { RouterLink } from "../atoms/RouterLink";
import { ConfirmDialog } from "../molecules/ConfirmDialog";
import { ListRow } from "../molecules/ListRow";

const monthValue = (year: number, month: number) => `${year}-${String(month).padStart(2, "0")}`;

export function BudgetOverview(props: { accountId: string }) {
  const now = new Date();
  const [budgets, setBudgets] = createSignal<Budget[] | null>(null);
  const [movements, setMovements] = createSignal<Movement[] | null>(null);
  const [selected, setSelected] = createSignal(monthValue(now.getFullYear(), now.getMonth() + 1));
  const [error, setError] = createSignal<string | null>(null);
  const [deletingId, setDeletingId] = createSignal<string | null>(null);
  const [confirmOpen, setConfirmOpen] = createSignal(false);
  const [deleting, setDeleting] = createSignal(false);

  // month options: the distinct budget months plus the selected one, most recent first
  const monthOptions = () => {
    const values = new Set<string>([selected()]);
    for (const b of budgets() ?? []) values.add(monthValue(b.year, b.month));
    return [...values].sort().reverse();
  };

  const selectedBudgets = () => (budgets() ?? []).filter((b) => monthValue(b.year, b.month) === selected());

  const spentFor = (category: string) =>
    sumCents((movements() ?? []).filter((m) => m.type === "Debit" && m.category === category).map((m) => m.value));

  async function loadMovements(year: number, month: number) {
    setMovements(await listMovementsByMonth(props.accountId, year, month));
  }

  async function reloadBudgets() {
    setBudgets(await listBudgets(props.accountId));
  }

  // the component body runs once on mount: load the budgets and the
  // movements of the current month
  void (async () => {
    try {
      await reloadBudgets();
      const [year, month] = selected().split("-").map(Number);
      await loadMovements(year, month);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function onMonthChange(e: Event) {
    const value = (e.currentTarget as HTMLSelectElement).value;
    setSelected(value);
    const [year, month] = value.split("-").map(Number);
    try {
      await loadMovements(year, month);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  function askDelete(b: Budget) {
    setDeletingId(b.id);
    setConfirmOpen(true);
  }

  async function confirmDelete() {
    const id = deletingId();
    if (!id) return;
    setDeleting(true);
    try {
      await deleteBudget(props.accountId, id);
      setConfirmOpen(false);
      await reloadBudgets();
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setDeleting(false);
      setDeletingId(null);
    }
  }

  return (
    <div class="flex flex-col gap-2">
      <div class="flex justify-between items-center">
        <h3 class="text-lg font-semibold">Budgets</h3>
        <RouterLink to={`/accounts/${props.accountId}/budgets/new`} class="link text-sm">
          Add budget
        </RouterLink>
      </div>
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={budgets()} fallback={<Loading label="Loading budgets..." />}>
        <label class="block text-sm font-medium">
          Month{" "}
          <select aria-label="budget month" class="input w-auto" value={selected()} onChange={onMonthChange}>
            <For each={monthOptions()}>{(v) => <option value={v}>{v}</option>}</For>
          </select>
        </label>
        <Show when={movements()} fallback={<Loading label="Loading spending..." />}>
          <Show when={selectedBudgets().length > 0} fallback={<EmptyState>No budgets for this month</EmptyState>}>
            <ul class="flex flex-col gap-2">
              <For each={selectedBudgets()}>
                {(b) => {
                  const spent = () => spentFor(b.category);
                  const amount = () => Math.round(parseFloat(b.amount) * 100);
                  const over = () => spent() > amount();
                  return (
                    <ListRow
                      left={<span class="font-medium">{b.category}</span>}
                      right={
                        <>
                          <span>
                            {formatCents(spent())} / {b.amount}
                          </span>
                          <Badge tone={over() ? "red" : "green"}>{over() ? "Over" : "On track"}</Badge>
                          <RouterLink
                            to={`/accounts/${props.accountId}/budgets/${b.id}/edit`}
                            class="link text-sm"
                            ariaLabel={`Edit budget ${b.category}`}
                          >
                            Edit
                          </RouterLink>
                          <button
                            type="button"
                            class="link text-sm"
                            aria-label={`Delete budget ${b.category}`}
                            onClick={() => askDelete(b)}
                          >
                            Delete
                          </button>
                        </>
                      }
                    />
                  );
                }}
              </For>
            </ul>
          </Show>
        </Show>
      </Show>
      <ConfirmDialog
        open={confirmOpen()}
        title="Delete budget"
        message="Delete this budget? This cannot be undone."
        confirmLabel="Confirm"
        busy={deleting()}
        onConfirm={confirmDelete}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  );
}
