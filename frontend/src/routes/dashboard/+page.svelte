<script>
  import { page } from '$app/state';
  import Sidebar from '#lib/components/Sidebar.svelte';
  import ListCard from '#lib/components/ListCard.svelte';
  import ListDialog from '#lib/components/ListDialog.svelte';
  import ConfirmDialog from '#lib/components/ConfirmDialog.svelte';
  import { user, lists as mockLists } from '#lib/mock/dashboard.js';

  // Visit /dashboard?empty to preview the empty state.
  // Held in the browser only, so changes are lost on refresh.
  let lists = $state(page.url.searchParams.has('empty') ? [] : [...mockLists]);
  let creating = $state(false);
  /** @type {{ id: number, name: string } | null} */
  let editing = $state(null);
  /** @type {{ id: number, name: string, open: number } | null} */
  let deleting = $state(null);
  let openTotal = $derived(lists.reduce((sum, list) => sum + list.open, 0));
  const firstName = user.name.split(' ')[0];

  /** @param {string} name */
  function renameList(name) {
    lists = lists.map((list) => (list.id === editing?.id ? { ...list, name } : list));
  }

  function deleteList() {
    lists = lists.filter((list) => list.id !== deleting?.id);
  }

  /** @param {string} name */
  function createList(name) {
    const id = Math.max(0, ...lists.map((list) => list.id)) + 1;
    lists.push({ id, name, open: 0, done: 0 });
  }
</script>

<div class="flex min-h-screen flex-col bg-slate-50 text-slate-900 md:flex-row">
  <Sidebar {user} {lists} />

  <main class="flex-1 p-4 md:p-6">
    <header class="flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-2xl font-bold">
          {lists.length ? `Welcome back, ${firstName}` : `Welcome to TaskFlow, ${firstName}`}
        </h1>
        <p class="text-sm text-slate-500">
          {lists.length
            ? `You have ${openTotal} outstanding tasks across ${lists.length} lists.`
            : 'Create a list to start organizing your personal tasks.'}
        </p>
      </div>
      <button type="button" onclick={() => (creating = true)} class="rounded-md bg-blue-800 px-4 py-2 text-sm font-semibold text-white">
        + Create New List
      </button>
    </header>

    {#if lists.length}
      <div class="mt-6 grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
        {#each lists as list (list.id)}
          <ListCard
            {list}
            onrename={(selected) => (editing = selected)}
            ondelete={(selected) => (deleting = selected)}
          />
        {/each}
      </div>
    {:else}
      <div class="mx-auto mt-24 max-w-sm rounded-lg border border-slate-200 bg-white p-6 text-center">
        <h2 class="font-semibold">No task lists yet</h2>
        <p class="mt-2 text-sm text-slate-500">
          Group your tasks into focused lists, like groceries, home projects or reading, and track what still needs attention.
        </p>
        <button type="button" onclick={() => (creating = true)} class="mt-4 rounded-md bg-blue-800 px-4 py-2 text-sm font-semibold text-white">
          + Create your first list
        </button>
      </div>
    {/if}
  </main>

  {#if creating}
    <ListDialog onsave={createList} onclose={() => (creating = false)} />
  {/if}

  {#if editing}
    <ListDialog initialName={editing.name} onsave={renameList} onclose={() => (editing = null)} />
  {/if}

  {#if deleting}
    <ConfirmDialog
      title={`Delete "${deleting.name}"?`}
      message={`This will permanently remove the list and its tasks (${deleting.open} open). This cannot be undone.`}
      confirmLabel="Delete list"
      onconfirm={deleteList}
      onclose={() => (deleting = null)}
    />
  {/if}
</div>
