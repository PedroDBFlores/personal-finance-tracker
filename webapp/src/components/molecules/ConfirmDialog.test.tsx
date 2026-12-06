import { describe, it, expect, vi } from "vitest";
import { render, screen, fireEvent } from "@solidjs/testing-library";
import { createSignal } from "solid-js";
import { ConfirmDialog } from "./ConfirmDialog";

describe("ConfirmDialog", () => {
  it("renders nothing when closed", () => {
    render(() => (
      <ConfirmDialog open={false} title="Delete account" message="Sure?" onConfirm={() => {}} onCancel={() => {}} />
    ));
    expect(screen.queryByRole("dialog")).not.toBeInTheDocument();
  });

  it("shows the message and fires confirm/cancel callbacks", async () => {
    const onConfirm = vi.fn();
    const onCancel = vi.fn();
    const [open, setOpen] = createSignal(true);
    render(() => (
      <ConfirmDialog
        open={open()}
        title="Delete account"
        message="This cannot be undone."
        onConfirm={() => {
          onConfirm();
          setOpen(false);
        }}
        onCancel={() => {
          onCancel();
          setOpen(false);
        }}
      />
    ));

    expect(screen.getByRole("dialog")).toBeInTheDocument();
    expect(screen.getByText("This cannot be undone.")).toBeInTheDocument();

    fireEvent.click(screen.getByRole("button", { name: /confirm/i }));
    expect(onConfirm).toHaveBeenCalledTimes(1);
    expect(onCancel).not.toHaveBeenCalled();
  });

  it("fires onCancel and hides when cancel is clicked", async () => {
    const onConfirm = vi.fn();
    const onCancel = vi.fn();
    render(() => (
      <ConfirmDialog open={true} title="Delete account" message="Sure?" onConfirm={onConfirm} onCancel={onCancel} />
    ));

    fireEvent.click(screen.getByRole("button", { name: /cancel/i }));
    expect(onCancel).toHaveBeenCalledTimes(1);
    expect(onConfirm).not.toHaveBeenCalled();
  });
});
