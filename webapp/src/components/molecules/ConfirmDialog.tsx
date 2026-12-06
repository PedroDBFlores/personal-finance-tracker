import { Show } from "solid-js";

type ConfirmDialogProps = {
  open: boolean;
  title: string;
  message: string;
  confirmLabel?: string;
  cancelLabel?: string;
  busy?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

export function ConfirmDialog(props: ConfirmDialogProps) {
  return (
    <Show when={props.open}>
      <div class="fixed inset-0 bg-black/50 flex items-center justify-center p-4" role="presentation">
        <div class="card bg-white dark:bg-gray-800 max-w-md w-full" role="dialog" aria-modal="true" aria-label={props.title}>
          <h3 class="text-lg font-semibold mb-2">{props.title}</h3>
          <p class="text-sm text-gray-600 dark:text-gray-300 mb-4">{props.message}</p>
          <div class="flex gap-3 justify-end">
            <button type="button" class="btn-danger" disabled={props.busy} onClick={props.onConfirm}>
              {props.confirmLabel ?? "Confirm"}
            </button>
            <button type="button" class="link-muted self-center" disabled={props.busy} onClick={props.onCancel}>
              {props.cancelLabel ?? "Cancel"}
            </button>
          </div>
        </div>
      </div>
    </Show>
  );
}
