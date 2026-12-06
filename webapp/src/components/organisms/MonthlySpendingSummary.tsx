import { createSignal, For, Show } from "solid-js";
import type { MovementMonth } from "../../api";
import { listMovementMonths, listMovementsByMonth } from "../../api";
import { formatCents, sumCents } from "../../money";
import { EmptyState } from "../atoms/EmptyState";
import { Loading } from "../atoms/Loading";
import { ListRow } from "../molecules/ListRow";

type MonthSummary = {
  year: number;
  month: number;
  income: number; // cents
  expenses: number; // cents
};

const monthLabel = (m: MovementMonth) => `${m.year}-${String(m.month).padStart(2, "0")}`;

export function MonthlySpendingSummary(props: { accountId: string }) {
  const [summaries, setSummaries] = createSignal<MonthSummary[] | null>(null);
  const [error, setError] = createSignal<string | null>(null);

  // the component body runs once on mount: load every month and total its movements
  void (async () => {
    try {
      const months = await listMovementMonths(props.accountId);
      const result = await Promise.all(
        months.map(async (m) => {
          const movements = await listMovementsByMonth(props.accountId, m.year, m.month);
          return {
            year: m.year,
            month: m.month,
            income: sumCents(movements.filter((mv) => mv.type === "Credit").map((mv) => mv.value)),
            expenses: sumCents(movements.filter((mv) => mv.type === "Debit").map((mv) => mv.value)),
          };
        }),
      );
      setSummaries(result);
      setError(null);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    }
  })();

  return (
    <div class="flex flex-col gap-2">
      <Show when={error()}>
        <p role="alert" class="text-red-500">
          {error()}
        </p>
      </Show>
      <Show when={summaries()} fallback={<Loading label="Loading monthly summary..." />}>
        {(list) => (
          <Show when={list().length > 0} fallback={<EmptyState>No movements yet</EmptyState>}>
            <ul class="flex flex-col gap-2">
              <For each={list()}>
                {(s) => (
                  <ListRow
                    left={<span class="font-medium">{monthLabel(s)}</span>}
                    right={
                      <span
                        class={`text-sm ${s.income - s.expenses >= 0 ? "text-green-600" : "text-red-600"}`}
                      >
                        in {formatCents(s.income)} · out {formatCents(s.expenses)} · net {formatCents(s.income - s.expenses)}
                      </span>
                    }
                  />
                )}
              </For>
            </ul>
          </Show>
        )}
      </Show>
    </div>
  );
}
