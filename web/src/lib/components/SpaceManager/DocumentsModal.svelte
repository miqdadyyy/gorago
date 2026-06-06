<script lang="ts">
  import type { Space } from '../../types/index.js';
  import { ingestionStatusFromCode, ingestionStatusLabel, INGESTION_STATUS } from '../../types/index.js';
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

  // Subscribe to document status SSE when modal opens and has processing documents
  $effect(() => {
    if (open && space.documents.some((d) => d.ingestionStatus < INGESTION_STATUS.FINISH_PAGE_INGESTION)) {
      spaces.subscribeDocumentStatus(space.id);
    }
    return () => {
      if (open) {
        spaces.unsubscribeDocumentStatus(space.id);
      }
    };
  });

  let fileInput: HTMLInputElement | undefined = $state();
  let selectedFiles = $state<File[]>([]);
  let uploading = $state(false);

  function handleSelectClick() {
    fileInput?.click();
  }

  function handleFileChange(e: Event) {
    const input = e.target as HTMLInputElement;
    const files = input.files;
    if (!files || files.length === 0) return;

    const pdfFiles = Array.from(files).filter(f => f.type === 'application/pdf');
    selectedFiles = [...selectedFiles, ...pdfFiles];
    input.value = '';
  }

  function removeSelectedFile(index: number) {
    selectedFiles = selectedFiles.filter((_, i) => i !== index);
  }

  async function handleSubmit() {
    if (selectedFiles.length === 0) return;
    uploading = true;
    try {
      await spaces.uploadDocuments(space.id, selectedFiles);
      selectedFiles = [];
    } finally {
      uploading = false;
    }
  }

  function handleRemove(docId: number) {
    spaces.removeDocument(space.id, docId);
  }

  function statusClass(ingestionStatus: number): string {
    const status = ingestionStatusFromCode(ingestionStatus);
    switch (status) {
      case 'uploaded': return 'status-uploaded';
      case 'processing': return 'status-processing';
      case 'completed': return 'status-completed';
      case 'failed': return 'status-failed';
      default: return '';
    }
  }

  function isProcessing(ingestionStatus: number): boolean {
    return ingestionStatusFromCode(ingestionStatus) === 'processing';
  }

  function formatFileSize(bytes: number): string {
    if (bytes < 1024) return `${bytes} B`;
    if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`;
    return `${(bytes / (1024 * 1024)).toFixed(1)} MB`;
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
        {#if !space.documents || space.documents.length === 0}
          <p class="empty">No documents uploaded yet.</p>
        {:else}
          {#each space.documents as doc (doc.id)}
            <div class="doc-item">
              <div class="doc-main">
                <span class="doc-name">{doc.name}</span>
                <span class="doc-meta">
                  {#if doc.totalPages > 0}
                    {doc.totalPages} pages &middot;
                  {/if}
                  {formatFileSize(doc.fileSize)}
                </span>
              </div>
              <div class="doc-right">
                <span class="status {statusClass(doc.ingestionStatus)}">
                  {#if isProcessing(doc.ingestionStatus)}
                    <span class="spinner"></span>
                  {/if}
                  {ingestionStatusLabel(doc.ingestionStatus)}
                </span>
                <div class="doc-actions">
                  <button class="action-btn remove" onclick={() => handleRemove(doc.id)} title="Remove">
                    ×
                  </button>
                </div>
              </div>
            </div>
          {/each}
        {/if}
      </div>

      {#if selectedFiles.length > 0}
        <div class="selected-files">
          <div class="selected-header">
            <span class="selected-label">Selected files ({selectedFiles.length})</span>
          </div>
          {#each selectedFiles as file, index}
            <div class="selected-item">
              <div class="selected-info">
                <span class="selected-name">{file.name}</span>
                <span class="selected-size">{formatFileSize(file.size)}</span>
              </div>
              <button
                class="action-btn remove"
                onclick={() => removeSelectedFile(index)}
                title="Remove"
                disabled={uploading}
              >×</button>
            </div>
          {/each}
        </div>
      {/if}

      <div class="modal-footer">
        {#if selectedFiles.length > 0}
          <div class="footer-actions">
            <button class="select-more-btn" onclick={handleSelectClick} disabled={uploading}>
              + Add more
            </button>
            <button class="submit-btn" onclick={handleSubmit} disabled={uploading}>
              {#if uploading}
                <span class="spinner"></span> Uploading...
              {:else}
                Upload {selectedFiles.length} {selectedFiles.length === 1 ? 'file' : 'files'}
              {/if}
            </button>
          </div>
        {:else}
          <button class="upload-btn" onclick={handleSelectClick}>
            Select PDFs
          </button>
        {/if}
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

  .doc-meta {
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

  .status-uploaded {
    color: #a3a3a3;
    background: rgba(163, 163, 163, 0.15);
  }

  .status-processing {
    color: #f59e0b;
    background: rgba(245, 158, 11, 0.15);
  }

  .status-completed {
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

  .action-btn.remove {
    color: var(--text-secondary);
  }

  .action-btn.remove:hover {
    color: #ef4444;
    background: var(--hover);
  }

  .action-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }

  /* Selected files section */
  .selected-files {
    border-top: 1px solid var(--border);
    padding: 0.5rem 1.5rem;
    max-height: 10rem;
    overflow-y: auto;
  }

  .selected-header {
    margin-bottom: 0.35rem;
  }

  .selected-label {
    font-size: 0.75rem;
    font-weight: 600;
    color: var(--accent);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .selected-item {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.35rem 0;
    gap: 0.5rem;
  }

  .selected-info {
    display: flex;
    align-items: baseline;
    gap: 0.5rem;
    min-width: 0;
    flex: 1;
  }

  .selected-name {
    font-size: 0.8rem;
    color: var(--text-primary);
    white-space: nowrap;
    overflow: hidden;
    text-overflow: ellipsis;
  }

  .selected-size {
    font-size: 0.7rem;
    color: var(--text-secondary);
    flex-shrink: 0;
  }

  /* Footer */
  .modal-footer {
    padding: 0.75rem 1.5rem;
    border-top: 1px solid var(--border);
  }

  .footer-actions {
    display: flex;
    gap: 0.5rem;
  }

  .select-more-btn {
    flex: 0 0 auto;
    padding: 0.5rem 0.75rem;
    background: var(--bg-tertiary);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: 0.5rem;
    font-size: 0.85rem;
    cursor: pointer;
  }

  .select-more-btn:hover:not(:disabled) {
    background: var(--hover);
  }

  .select-more-btn:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .submit-btn {
    flex: 1;
    display: inline-flex;
    align-items: center;
    justify-content: center;
    gap: 0.4rem;
    padding: 0.5rem;
    background: var(--accent);
    color: #fff;
    border: none;
    border-radius: 0.5rem;
    font-size: 0.9rem;
    cursor: pointer;
  }

  .submit-btn:hover:not(:disabled) {
    opacity: 0.9;
  }

  .submit-btn:disabled {
    opacity: 0.6;
    cursor: not-allowed;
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
