<script lang="ts">
  import type { Space, IngestionStatus } from '../../types/index.js';
  import { spaces } from '../../stores/spaces.svelte.js';

  let {
    space,
    open,
    onclose,
  }: {
    space: Space;
    open: boolean;
    onclose: () => void;
  } = $props();

  let fileInput: HTMLInputElement | undefined = $state();

  function handleUploadClick() {
    fileInput?.click();
  }

  function handleFileChange(e: Event) {
    const input = e.target as HTMLInputElement;
    const files = input.files;
    if (!files) return;
    for (const file of files) {
      if (file.type === 'application/pdf') {
        spaces.uploadDocument(space.id, file);
      }
    }
    input.value = '';
  }

  function handleRetry(docId: string) {
    spaces.retryIngestion(space.id, docId);
  }

  function handleRemove(docId: string) {
    spaces.removeDocument(space.id, docId);
  }

  function statusLabel(status: IngestionStatus): string {
    switch (status) {
      case 'pending': return 'Pending';
      case 'in_progress': return 'Processing...';
      case 'success': return 'Ready';
      case 'failed': return 'Failed';
    }
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose();
  }

  function handleBackdropClick(e: MouseEvent) {
    if (e.target === e.currentTarget) onclose();
  }
</script>

{#if open}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="backdrop" onclick={handleBackdropClick} onkeydown={handleKeydown}>
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="modal" onkeydown={handleKeydown}>
      <div class="modal-header">
        <h2 class="title">{space.name} — Documents</h2>
        <button class="close-btn" onclick={onclose}>&times;</button>
      </div>

      <div class="doc-list">
        {#if space.documents.length === 0}
          <p class="empty">No documents uploaded yet.</p>
        {:else}
          {#each space.documents as doc (doc.id)}
            <div class="doc-item">
              <div class="doc-main">
                <span class="doc-name">{doc.name}</span>
                {#if doc.ingestionStatus === 'success' && doc.pageCount > 0}
                  <span class="doc-pages">{doc.pageCount} pages</span>
                {/if}
              </div>
              <div class="doc-right">
                <span class="status status-{doc.ingestionStatus.replace('_', '-')}">
                  {#if doc.ingestionStatus === 'in_progress'}
                    <span class="spinner"></span>
                  {/if}
                  {statusLabel(doc.ingestionStatus)}
                </span>
                <div class="doc-actions">
                  {#if doc.ingestionStatus === 'failed'}
                    <button class="action-btn retry" onclick={() => handleRetry(doc.id)} title="Retry">
                      ↻
                    </button>
                  {/if}
                  <button class="action-btn remove" onclick={() => handleRemove(doc.id)} title="Remove">
                    ×
                  </button>
                </div>
              </div>
            </div>
          {/each}
        {/if}
      </div>

      <div class="modal-footer">
        <button class="upload-btn" onclick={handleUploadClick}>
          Upload PDFs
        </button>
        <input
          bind:this={fileInput}
          type="file"
          accept=".pdf"
          multiple
          onchange={handleFileChange}
          class="file-input"
        />
      </div>
    </div>
  </div>
{/if}

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.5);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 100;
  }

  .modal {
    background: var(--bg-secondary);
    border: 1px solid var(--border);
    border-radius: 0.75rem;
    width: 100%;
    max-width: 32rem;
    max-height: 70vh;
    display: flex;
    flex-direction: column;
    box-shadow: var(--shadow);
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 1.25rem 1.5rem 1rem;
    border-bottom: 1px solid var(--border);
  }

  .title {
    font-size: 1.1rem;
    font-weight: 600;
    margin: 0;
  }

  .close-btn {
    background: none;
    border: none;
    color: var(--text-secondary);
    font-size: 1.25rem;
    cursor: pointer;
    padding: 0.25rem 0.4rem;
    border-radius: 0.25rem;
    line-height: 1;
  }

  .close-btn:hover {
    color: var(--text-primary);
    background: var(--hover);
  }

  .doc-list {
    flex: 1;
    overflow-y: auto;
    padding: 0.75rem 1.5rem;
  }

  .empty {
    color: var(--text-secondary);
    text-align: center;
    padding: 2rem 0;
    margin: 0;
  }

  .doc-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.6rem 0;
    border-bottom: 1px solid var(--border);
    gap: 0.75rem;
  }

  .doc-item:last-child {
    border-bottom: none;
  }

  .doc-main {
    display: flex;
    flex-direction: column;
    gap: 0.15rem;
    min-width: 0;
    flex: 1;
  }

  .doc-name {
    font-size: 0.875rem;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .doc-pages {
    font-size: 0.75rem;
    color: var(--text-secondary);
  }

  .doc-right {
    display: flex;
    align-items: center;
    gap: 0.5rem;
    flex-shrink: 0;
  }

  .status {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    font-size: 0.7rem;
    padding: 0.15rem 0.5rem;
    border-radius: 9999px;
    white-space: nowrap;
  }

  .status-pending {
    color: #a3a3a3;
    background: rgba(163, 163, 163, 0.15);
  }

  .status-in-progress {
    color: #f59e0b;
    background: rgba(245, 158, 11, 0.15);
  }

  .status-success {
    color: #22c55e;
    background: rgba(34, 197, 94, 0.15);
  }

  .status-failed {
    color: #ef4444;
    background: rgba(239, 68, 68, 0.15);
  }

  .spinner {
    display: inline-block;
    width: 0.6rem;
    height: 0.6rem;
    border: 1.5px solid currentColor;
    border-top-color: transparent;
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to { transform: rotate(360deg); }
  }

  .doc-actions {
    display: flex;
    gap: 0.2rem;
  }

  .action-btn {
    background: none;
    border: none;
    cursor: pointer;
    padding: 0.15rem 0.35rem;
    border-radius: 0.25rem;
    font-size: 0.9rem;
    line-height: 1;
  }

  .action-btn.retry {
    color: #f59e0b;
  }

  .action-btn.retry:hover {
    background: rgba(245, 158, 11, 0.15);
  }

  .action-btn.remove {
    color: var(--text-secondary);
  }

  .action-btn.remove:hover {
    color: #ef4444;
    background: var(--hover);
  }

  .modal-footer {
    padding: 0.75rem 1.5rem;
    border-top: 1px solid var(--border);
  }

  .upload-btn {
    width: 100%;
    padding: 0.5rem;
    background: var(--accent);
    color: #fff;
    border: none;
    border-radius: 0.5rem;
    font-size: 0.9rem;
    cursor: pointer;
  }

  .upload-btn:hover {
    opacity: 0.9;
  }

  .file-input {
    display: none;
  }
</style>
