import { createSignal, For, Show } from "solid-js";
import type { Movement, MovementMonth } from "../../api";
import { deleteMovement, listMovementMonths, listMovementsByMonth } from "../../api";
import { Badge } from "../atoms/Badge";
import { EmptyState } from "../atoms/EmptyState";
import { Loading } from "../atoms/Loading";
import { RouterLink } from "../atoms/RouterLink";
import { ConfirmDialog } from "../molecules/ConfirmDialog";
import { ListRow } from "../molecules/ListRow";

const monthValue = (m: MovementMonth) => `${m.year}-${m.month}`;
const monthLabel = (m: MovementMonth) => `${m.year}-${String(m.month).padStart(2, "0")}`;

export function MovementMonthBrowser(props: { accountId: string }) {
  const [months, setMonths] = createSignal<MovementMonth[] | null>(null);
  const [selected, setSelected] = createSignal<MovementMonth | null>(null);
  const [movements, setMovements] = createSignal<Movement[] | null>(null);
  const [categoryFilter, setCategoryFilter] = createSignal("");
  const [textFilter, setTextFilter] = createSignal("");
  const [typeFilter, setTypeFilter] = createSignal("");
  const [dateFrom, setDateFrom] = createSignal("");
  const [dateTo, setDateTo] = createSignal("");
  const [error, setError] = createSignal<string | null>(null);
  const [deletingId, setDeletingId] = createSignal<string | null>(null);
  const [confirmOpen, setConfirmOpen] = createSignal(false);
  const [deleting, setDeleting] = createSignal(false);

  const categories = () =>
    [...new Set((movements() ?? []).map((m) => m.category).filter((c) => c !== ""))].sort();

  const visibleMovements = () => {
    const category = categoryFilter();
    const text = textFilter().trim().toLowerCase();
    const type = typeFilter();
    const from = dateFrom();
    const to = dateTo();
    return (movements() ?? []).filter((m) => {
      if (category !== "" && m.category !== category) return false;
      if (text !== "" && !m.description.toLowerCase().includes(text)) return false;
      if (type !== "" && m.type !== type) return false;
      // ISO timestamps compare lexicographically by their date part (YYYY-MM-DD)
      const day = m.date.slice(0, 10);
      if (from !== "" && day < from) return false;
      if (to !== "" && day > to) return false;
      return true;
    });
  };

  async function loadMovements(ym: MovementMonth) {
    setMovements(await listMovementsByMonth(props.accountId, ym.year, ym.month));
    setCategoryFilter("");
    setTextFilter("");
    setTypeFilter("");
    setDateFrom("");
    setDateTo("");
  }

  // the component body runs once on mount: load the months and default the
  // selection to the most recent one (the API returns pairs most recent first)
  void (async () => {
    try {
      const list = await listMovementMonths(props.accountId);
      setMonths(list);
      if (list.length > 0) {
        setSelected(list[0]);
        await loadMovements(list[0]);
      } else {
        setMovements([]);
      }
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  async function reload() {
    const ym = selected();
    if (ym) await loadMovements(ym);
  }

  function askDelete(m: Movement) {
    setDeletingId(m.id);
    setConfirmOpen(true);
  }

  async function confirmDelete() {
    const id = deletingId();
    if (!id) return;
    setDeleting(true);
    try {
      await deleteMovement(props.accountId, id);
      setConfirmOpen(false);
      await reload();
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setDeleting(false);
      setDeletingId(null);
    }
  }

  async function onMonthChange(e: Event) {
    const ym = months()?.find((m) => monthValue(m) === (e.currentTarget as HTMLSelectElement).value);
    if (!ym) return;
    setSelected(ym);
    try {
      await loadMovements(ym);
      setError(null);
    } catch (err) {
      setError(err instanceof Error ? err.message : String(err));
    }
  }

  return (
    <div class="flex flex-col gap-2">
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={months()} fallback={<Loading label="Loading months..." />}>
        {(list) => (
          <Show when={list().length > 0} fallback={<EmptyState>No movements yet</EmptyState>}>
            <div class="flex gap-3">
              <label class="block text-sm font-medium">
                Month{" "}
                <select aria-label="month" class="input w-auto" value={monthValue(selected()!)} onChange={onMonthChange}>
                  <For each={list()}>
                    {(m) => <option value={monthValue(m)}>{monthLabel(m)}</option>}
                  </For>
                </select>
              </label>
              <Show when={categories().length > 0}>
                <label class="block text-sm font-medium">
                  Category{" "}
                  <select
                    aria-label="category"
                    class="input w-auto"
                    value={categoryFilter()}
                    onChange={(e) => setCategoryFilter(e.currentTarget.value)}
                  >
                    <option value="">All</option>
                    <For each={categories()}>{(c) => <option value={c}>{c}</option>}</For>
                  </select>
                </label>
              </Show>
            </div>
            <Show when={movements()} fallback={<Loading label="Loading movements..." />}>
              <div class="flex flex-wrap gap-3 items-end">
                <label class="block text-sm font-medium">
                  Search{" "}
                  <input
                    aria-label="filter text"
                    class="input w-auto"
                    type="text"
                    placeholder="Description..."
                    value={textFilter()}
                    onInput={(e) => setTextFilter(e.currentTarget.value)}
                  />
                </label>
                <label class="block text-sm font-medium">
                  Type{" "}
                  <select
                    aria-label="filter type"
                    class="input w-auto"
                    value={typeFilter()}
                    onChange={(e) => setTypeFilter(e.currentTarget.value)}
                  >
                    <option value="">All</option>
                    <option value="Credit">Credit</option>
                    <option value="Debit">Debit</option>
                  </select>
                </label>
                <label class="block text-sm font-medium">
                  From{" "}
                  <input
                    aria-label="from date"
                    class="input w-auto"
                    type="date"
                    value={dateFrom()}
                    onInput={(e) => setDateFrom(e.currentTarget.value)}
                  />
                </label>
                <label class="block text-sm font-medium">
                  To{" "}
                  <input
                    aria-label="to date"
                    class="input w-auto"
                    type="date"
                    value={dateTo()}
                    onInput={(e) => setDateTo(e.currentTarget.value)}
                  />
                </label>
              </div>
              <Show
                when={visibleMovements().length > 0}
                fallback={<p class="text-sm text-gray-500 dark:text-gray-400">No movements match the filters</p>}
              >
                <ul class="flex flex-col gap-2">
                  <For each={visibleMovements()}>
                    {(m) => (
                      <ListRow
                        left={<span class="font-medium">{m.description}</span>}
                        right={
                          <>
                            <Show when={m.category !== ""}>
                              <Badge tone="purple">{m.category}</Badge>
                            </Show>
                            <Badge tone={m.type === "Credit" ? "green" : "red"}>{m.type}</Badge>
                            <span>
                              {m.type === "Debit" ? "-" : "+"}
                              {m.value}
                            </span>
                            <RouterLink
                              to={`/accounts/${props.accountId}/movements/${m.id}/edit`}
                              class="link text-sm"
                              ariaLabel={`Edit movement ${m.description}`}
                            >
                              Edit
                            </RouterLink>
                            <button
                              type="button"
                              class="link text-sm"
                              aria-label={`Delete movement ${m.description}`}
                              onClick={() => askDelete(m)}
                            >
                              Delete
                            </button>
                          </>
                        }
                      />
                    )}
                  </For>
                </ul>
              </Show>
            </Show>
          </Show>
        )}
      </Show>
      <ConfirmDialog
        open={confirmOpen()}
        title="Delete movement"
        message="Delete this movement? This cannot be undone."
        confirmLabel="Confirm"
        busy={deleting()}
        onConfirm={confirmDelete}
        onCancel={() => setConfirmOpen(false)}
      />
    </div>
  );
}
