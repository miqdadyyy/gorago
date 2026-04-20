<script lang="ts">
  import type { Space } from '../../types/index.js';

  let {
    space,
    onclick,
    ondelete,
    onviewdocs,
  }: {
    space: Space;
    onclick: () => void;
    ondelete: (id: string) => void;
    onviewdocs: (space: Space) => void;
  } = $props();

  function handleDelete(e: MouseEvent) {
    e.stopPropagation();
    if (window.confirm(`Delete space "${space.name}"? This cannot be undone.`)) {
      ondelete(space.id);
    }
  }

  function handleViewDocs(e: MouseEvent) {
    e.stopPropagation();
    onviewdocs(space);
  }

  let documentCount = $derived(space.documents.length);
  let documentLabel = $derived(documentCount === 1 ? '1 document' : `${documentCount} documents`);
</script>

<!-- svelte-ignore a11y_click_events_have_key_events -->
<!-- svelte-ignore a11y_no_static_element_interactions -->
<div class="card" onclick={onclick}>
  <button class="delete-btn" onclick={handleDelete} aria-label="Delete space">
    &times;
  </button>

  <h3 class="name">{space.name}</h3>

  {#if space.description}
    <p class="description">{space.description}</p>
  {/if}

  <span class="doc-count">{documentLabel}</span>

  <button class="view-docs-btn" onclick={handleViewDocs}>
    View PDFs
  </button>
</div>

<style>
  .card {
    position: relative;
    background: var(--bg-secondary);
    box-shadow: var(--shadow);
    border: 1px solid var(--border);
    border-radius: 0.75rem;
    padding: 1.25rem;
    cursor: pointer;
    transition: transform 0.15s ease, border-color 0.15s ease;
  }

  .card:hover {
    transform: translateY(-2px);
    border-color: var(--accent);
  }

  .delete-btn {
    position: absolute;
    top: 0.5rem;
    right: 0.5rem;
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 1.25rem;
    line-height: 1;
    padding: 0.25rem 0.4rem;
    border-radius: 0.25rem;
    cursor: pointer;
  }

  .delete-btn:hover {
    color: #ef4444;
    background: var(--hover);
  }

  .name {
    font-size: 1.1rem;
    font-weight: 600;
    margin-bottom: 0.5rem;
    padding-right: 1.5rem;
  }

  .description {
    color: var(--text-secondary);
    font-size: 0.875rem;
    display: -webkit-box;
    -webkit-line-clamp: 2;
    line-clamp: 2;
    -webkit-box-orient: vertical;
    overflow: hidden;
    margin-bottom: 0.75rem;
  }

  .doc-count {
    display: block;
    font-size: 0.8rem;
    color: var(--text-secondary);
    margin-bottom: 0.5rem;
  }

  .view-docs-btn {
    background: none;
    border: none;
    color: var(--accent);
    font-size: 0.8rem;
    padding: 0;
    cursor: pointer;
  }

  .view-docs-btn:hover {
    text-decoration: underline;
  }
</style>
