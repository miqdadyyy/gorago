<script lang="ts">
  import { ui, closeFlyout } from '../../stores/ui.svelte.js';
  import { spaces } from '../../stores/spaces.svelte.js';
  import type { Document } from '../../types/index.js';
  import PdfViewer from './PdfViewer.svelte';

  let currentPage = $state(1);
  let totalPages = $state(0);

  function findDocument(documentId: string): Document | undefined {
    for (const space of spaces.list) {
      const doc = space.documents.find((d) => d.id === documentId);
      if (doc) return doc;
    }
    return undefined;
  }

  let source = $derived(ui.selectedSource);
  let document = $derived(source ? findDocument(source.documentId) : undefined);

  // Reset page when selected source changes
  $effect(() => {
    if (source) {
      currentPage = source.page;
    }
  });

  function handlePageCount(total: number) {
    totalPages = total;
  }

  function prevPage() {
    if (currentPage > 1) currentPage--;
  }

  function nextPage() {
    if (currentPage < totalPages) currentPage++;
  }

  function handleOpenExternal() {
    if (document) {
      window.open(`${document.url}#page=${currentPage}`, '_blank');
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      closeFlyout();
    }
  }
</script>

<svelte:window onkeydown={handleKeydown} />

<aside class="pdf-flyout" class:open={ui.flyoutOpen}>
  {#if source && document}
    <header class="flyout-header">
      <div class="header-info">
        <h3 class="doc-name">{document.name}</h3>
        <span class="page-label">Page {currentPage}</span>
      </div>
      <div class="header-actions">
        <button class="open-external-btn" onclick={handleOpenExternal} title="Open PDF in new tab">↗</button>
        <button class="close-btn" onclick={closeFlyout} aria-label="Close flyout">&#10005;</button>
      </div>
    </header>

    <div class="flyout-body">
      <PdfViewer url={document.url} page={currentPage} verbatimText={source.verbatimText} onpagecount={handlePageCount} />
    </div>

    <footer class="flyout-footer">
      <button class="nav-btn" onclick={prevPage} disabled={currentPage <= 1}>
        &larr; Prev
      </button>
      <span class="page-indicator">{currentPage} / {totalPages}</span>
      <button class="nav-btn" onclick={nextPage} disabled={currentPage >= totalPages}>
        Next &rarr;
      </button>
    </footer>
  {/if}
</aside>

<style>
  .pdf-flyout {
    width: 400px;
    min-width: 400px;
    height: 100%;
    display: flex;
    flex-direction: column;
    background: var(--bg-secondary);
    border-left: 1px solid var(--border);
    transform: translateX(100%);
    transition: transform 0.3s ease;
    overflow: hidden;
  }

  .pdf-flyout.open {
    transform: translateX(0);
  }

  .flyout-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border);
    gap: 0.5rem;
  }

  .header-info {
    min-width: 0;
    flex: 1;
  }

  .doc-name {
    margin: 0;
    font-size: 0.875rem;
    font-weight: 600;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .page-label {
    font-size: 0.75rem;
    color: var(--text-secondary);
  }

  .header-actions {
    display: flex;
    align-items: center;
    gap: 0.25rem;
    flex-shrink: 0;
  }

  .open-external-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 1rem;
    padding: 0.25rem 0.5rem;
    border-radius: 4px;
    line-height: 1;
  }

  .open-external-btn:hover {
    background: var(--bg-tertiary);
    color: var(--accent);
  }

  .close-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    cursor: pointer;
    font-size: 1rem;
    padding: 0.25rem 0.5rem;
    border-radius: 4px;
    line-height: 1;
    flex-shrink: 0;
  }

  .close-btn:hover {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .flyout-body {
    flex: 1;
    overflow-y: auto;
    padding: 1rem;
  }

  .flyout-footer {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    border-top: 1px solid var(--border);
  }

  .nav-btn {
    background: var(--bg-tertiary);
    border: 1px solid var(--border);
    color: var(--text-primary);
    padding: 0.375rem 0.75rem;
    border-radius: 4px;
    cursor: pointer;
    font-size: 0.8125rem;
  }

  .nav-btn:hover:not(:disabled) {
    background: var(--accent);
    color: white;
    border-color: var(--accent);
  }

  .nav-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  .page-indicator {
    font-size: 0.8125rem;
    color: var(--text-secondary);
  }
</style>
