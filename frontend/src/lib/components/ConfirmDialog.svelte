<script>
  /** @type {{ title: string, message: string, confirmLabel: string, onconfirm: () => void, onclose: () => void }} */
  let { title, message, confirmLabel, onconfirm, onclose } = $props();

  function confirm() {
    onconfirm();
    onclose();
  }
</script>

<dialog
  class="m-auto w-[calc(100%-2rem)] max-w-sm rounded-lg p-5 text-slate-900 backdrop:bg-slate-900/40"
  aria-labelledby="confirm-dialog-title"
  {onclose}
  {@attach (dialog) => dialog.showModal()}
>
  <h2 id="confirm-dialog-title" class="font-semibold break-words">{title}</h2>
  <p class="mt-1 text-sm text-slate-500">{message}</p>
  <div class="mt-5 flex justify-end gap-2 text-sm font-semibold">
    <button type="button" class="rounded-md border border-slate-300 px-4 py-2" onclick={onclose}>Cancel</button>
    <button type="button" class="rounded-md bg-red-700 px-4 py-2 text-white" onclick={confirm}>{confirmLabel}</button>
  </div>
</dialog>
