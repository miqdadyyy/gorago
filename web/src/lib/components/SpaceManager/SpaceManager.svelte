<script lang="ts">
  import { onMount } from 'svelte';
  import type { Space } from '../../types/index.js';
  import { spaces } from '../../stores/spaces.svelte.js';
  import SpaceCard from './SpaceCard.svelte';
  import CreateSpaceModal from './CreateSpaceModal.svelte';
  import DocumentsModal from './DocumentsModal.svelte';

  let createModalOpen = $state(false);
  let docsModalOpen = $state(false);
  let docsModalSpaceId = $state<number | null>(null);
  let docsModalSpace = $derived(docsModalSpaceId != null ? spaces.list.find(s => s.id === docsModalSpaceId) ?? null : null);

  onMount(() => {
    spaces.fetchSpaces();
  });

  function handleCreate(name: string, description: string) {
    spaces.addSpace(name, description);
    createModalOpen = false;
  }

  function handleDelete(id: number) {
    spaces.deleteSpace(id);
  }

  function handleViewDocs(space: Space) {
    spaces.fetchSpace(space.id);
    docsModalSpaceId = space.id;
    docsModalOpen = true;
  }

  function navigateToSpace(id: number) {
    window.location.hash = `#/space/${id}`;
  }
</script>

<div class="container">
  <div class="header">
    <h2 class="title">Spaces</h2>
    <button class="create-btn" onclick={() => (createModalOpen = true)}>Create Space</button>
  </div>

  {#if spaces.error}
    <div class="error-state">
      <p>Error: {spaces.error}</p>
      <button class="retry-btn" onclick={() => spaces.fetchSpaces()}>Retry</button>
    </div>
  {/if}

  {#if spaces.loading && spaces.list.length === 0}
    <div class="loading-state">
      <p>Loading spaces...</p>
    </div>
  {:else if spaces.list.length === 0}
    <div class="empty-state">
      <p class="empty">No spaces yet</p>
      <button class="create-btn" onclick={() => (createModalOpen = true)}>Create Space</button>
    </div>
  {:else}
    <div class="grid">
      {#each spaces.list as space (space.id)}
        <SpaceCard
          {space}
          onclick={() => navigateToSpace(space.id)}
          ondelete={handleDelete}
          onviewdocs={handleViewDocs}
        />
      {/each}
    </div>
  {/if}
</div>

<CreateSpaceModal
  open={createModalOpen}
  onclose={() => (createModalOpen = false)}
  oncreate={handleCreate}
/>

{#if docsModalSpace}
  <DocumentsModal
    space={docsModalSpace}
    open={docsModalOpen}
    onclose={() => { docsModalOpen = false; docsModalSpaceId = null; }}
  />
{/if}

<style>
  .container {
    max-width: 72rem;
    margin: 0 auto;
    padding: 1.5rem;
  }

  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    margin-bottom: 1.5rem;
  }

  .title {
    font-size: 1.5rem;
    font-weight: 700;
  }

  .create-btn {
    background: var(--accent);
    color: #fff;
    border: none;
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.9rem;
    cursor: pointer;
  }

  .create-btn:hover {
    opacity: 0.9;
  }

  .error-state, .loading-state, .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin-top: 4rem;
    gap: 1rem;
  }

  .error-state {
    color: red;
  }

  .retry-btn {
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border);
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    cursor: pointer;
  }

  .empty {
    color: var(--text-secondary);
    text-align: center;
    margin: 0;
    font-size: 1.1rem;
  }

  .grid {
    display: grid;
    grid-template-columns: repeat(1, 1fr);
    gap: 1rem;
  }

  @media (min-width: 640px) {
    .grid {
      grid-template-columns: repeat(2, 1fr);
    }
  }

  @media (min-width: 1024px) {
    .grid {
      grid-template-columns: repeat(3, 1fr);
    }
  }
</style>
