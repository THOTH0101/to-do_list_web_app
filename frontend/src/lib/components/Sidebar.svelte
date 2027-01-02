<script>
  /** @type {{ user: { name: string, email: string }, lists: { id: number, name: string, open: number }[] }} */
  let { user, lists } = $props();
  let initials = $derived(user.name.split(' ').map((part) => part[0]).join(''));
</script>

<aside class="flex shrink-0 flex-col border-b border-slate-200 bg-white p-3 md:min-h-screen md:w-60 md:border-r md:border-b-0">
  <p class="px-2 py-2 text-lg font-bold">Kestrel</p>
  <div class="mt-2 hidden justify-between rounded-md bg-indigo-50 px-3 py-2 text-sm font-semibold text-blue-800 md:flex">
    <span>All Lists</span><span>{lists.length}</span>
  </div>
  <nav class="mt-4 hidden md:block" aria-label="Your lists">
    <p class="px-3 pb-2 text-xs text-slate-500">Your Lists</p>
    {#each lists as list (list.id)}
      <div class="flex justify-between gap-2 px-3 py-2 text-sm">
        <span class="truncate">{list.name}</span>
        <span class={list.open ? 'text-slate-500' : 'font-semibold text-emerald-700'}>{list.open}</span>
      </div>
    {:else}
      <p class="px-3 text-sm text-slate-500">No lists created yet.</p>
    {/each}
  </nav>
  <div class="flex items-center gap-2 pt-2 md:mt-auto md:border-t md:border-slate-200">
    <span class="grid size-8 place-items-center rounded-full bg-indigo-100 text-xs font-semibold">{initials}</span>
    <div class="min-w-0 flex-1 text-xs">
      <p class="font-semibold">{user.name}</p>
      <p class="truncate text-slate-500">{user.email}</p>
    </div>
    <button type="button" class="text-xs text-slate-600">Log out</button>
  </div>
</aside>
