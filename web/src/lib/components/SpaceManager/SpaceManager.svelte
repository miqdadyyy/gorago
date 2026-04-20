<script lang="ts">
  import type { Space } from '../../types/index.js';
  import { spaces } from '../../stores/spaces.svelte.js';
  import SpaceCard from './SpaceCard.svelte';
  import CreateSpaceModal from './CreateSpaceModal.svelte';
  import DocumentsModal from './DocumentsModal.svelte';

  let createModalOpen = $state(false);
  let docsModalOpen = $state(false);
  let docsModalSpace = $state<Space | null>(null);

  function handleCreate(name: string, description: string) {
    spaces.addSpace(name, description);
    createModalOpen = false;
  }

  function handleDelete(id: string) {
    spaces.deleteSpace(id);
  }

  function handleViewDocs(space: Space) {
    docsModalSpace = space;
    docsModalOpen = true;
  }

  function navigateToSpace(id: string) {
    window.location.hash = `#/space/${id}`;
  }
</script>

<div class="container">
  <div class="header">
    <h2 class="title">Spaces</h2>
    <button class="create-btn" onclick={() => (createModalOpen = true)}>Create Space</button>
  </div>

  {#if spaces.list.length === 0}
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
    onclose={() => { docsModalOpen = false; docsModalSpace = null; }}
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

  .empty-state {
    display: flex;
    flex-direction: column;
    align-items: center;
    justify-content: center;
    margin-top: 4rem;
    gap: 1rem;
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
