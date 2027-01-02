<script>
  import Icon from '#lib/components/Icon.svelte';
  /** @typedef {{ id: number, name: string, open: number, done: number }} List */
  /** @type {{ list: List, onrename: (list: List) => void, ondelete: (list: List) => void }} */
  let { list, onrename, ondelete } = $props();
  let complete = $derived(list.open === 0 && list.done > 0);
  let summary = $derived(
    complete
      ? `All ${list.done} tasks completed`
      : `${list.done} completed ${list.done === 1 ? 'task' : 'tasks'}`
  );
</script>

<article class="rounded-lg border border-slate-200 bg-white p-4">
  <div class="flex items-center justify-between gap-2">
    <h2 class="flex min-w-0 items-center gap-2 font-semibold">
      <Icon name={complete ? 'done' : 'list'} class={complete ? 'size-4 text-emerald-700' : 'size-4 text-blue-800'} />
      <span class="truncate">{list.name}</span>
    </h2>
    <span class={['shrink-0 rounded-full px-2 py-0.5 text-xs', complete ? 'bg-emerald-200 text-emerald-900' : 'bg-indigo-50 text-blue-800']}>
      {list.open} open
    </span>
  </div>
  <p class="mt-2 border-b border-slate-200 pb-3 text-sm text-slate-500">{summary}</p>
  <div class="mt-3 flex items-center gap-4 text-sm">
    <button type="button" class="mr-auto font-semibold text-blue-800">Open list</button>
    <button type="button" aria-label="Rename {list.name}" onclick={() => onrename(list)}><Icon name="pencil" /></button>
    <button type="button" aria-label="Delete {list.name}" onclick={() => ondelete(list)}><Icon name="trash" /></button>
  </div>
</article>
