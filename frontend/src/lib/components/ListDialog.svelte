<script>
  /** @type {{ onsave: (name: string) => void, onclose: () => void }} */
  let { onsave, onclose } = $props();
  let name = $state('');
  let error = $state('');

  /** @param {SubmitEvent} event */
  function submit(event) {
    event.preventDefault();
    const trimmed = name.trim();
    if (!trimmed) {
      error = 'Enter a list name.';
      return;
    }
    onsave(trimmed);
    onclose();
  }
</script>

<dialog
  class="m-auto w-[calc(100%-2rem)] max-w-sm rounded-lg p-5 text-slate-900 backdrop:bg-slate-900/40"
  aria-labelledby="list-dialog-title"
  {onclose}
  {@attach (dialog) => dialog.showModal()}
>
  <h2 id="list-dialog-title" class="font-semibold">Create new list</h2>
  <p class="text-sm text-slate-500">Give your task list a clear, memorable name.</p>
  <form onsubmit={submit} novalidate>
    <label class="mt-4 block text-sm">
      List name
      <input type="text" bind:value={name} oninput={() => (error = '')} placeholder="e.g. Weekend Reading" class="mt-1 w-full rounded-md border border-slate-300 px-3 py-2 text-sm" />
    </label>
    {#if error}
      <p class="mt-1 text-sm text-red-700" role="alert">{error}</p>
    {/if}
    <div class="mt-5 flex justify-end gap-2 text-sm font-semibold">
      <button type="button" class="rounded-md border border-slate-300 px-4 py-2" onclick={onclose}>Cancel</button>
      <button type="submit" class="rounded-md bg-blue-800 px-4 py-2 text-white">Create list</button>
    </div>
  </form>
</dialog>
