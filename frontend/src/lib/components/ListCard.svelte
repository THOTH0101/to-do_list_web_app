<script>
  let { list } = $props();
  let summary = $derived(
    list.open === 0 && list.done > 0
      ? `All ${list.done} tasks completed`
      : `${list.done} completed ${list.done === 1 ? 'task' : 'tasks'}`
  );
</script>

<article class="rounded-lg border border-slate-200 bg-white p-4">
  <div class="flex items-center justify-between gap-2">
    <h2 class="truncate font-semibold">{list.name}</h2>
    <span class={['shrink-0 rounded-full px-2 py-0.5 text-xs', list.open ? 'bg-indigo-50 text-blue-800' : 'bg-emerald-200 text-emerald-900']}>
      {list.open} open
    </span>
  </div>
  <p class="mt-2 border-b border-slate-200 pb-3 text-sm text-slate-500">{summary}</p>
  <div class="mt-3 flex items-center gap-4 text-sm">
    <button type="button" class="mr-auto font-semibold text-blue-800">Open list</button>
    <button type="button" aria-label="Rename {list.name}">✎</button>
    <button type="button" aria-label="Delete {list.name}">🗑</button>
  </div>
</article>
