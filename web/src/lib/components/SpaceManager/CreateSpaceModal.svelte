<script lang="ts">
  let {
    open,
    onclose,
    oncreate,
  }: {
    open: boolean;
    onclose: () => void;
    oncreate: (name: string, description: string) => void;
  } = $props();

  let name = $state('');
  let description = $state('');

  function handleSubmit(e: SubmitEvent) {
    e.preventDefault();
    if (!name.trim()) return;
    oncreate(name.trim(), description.trim());
    name = '';
    description = '';
  }

  function handleClose() {
    name = '';
    description = '';
    onclose();
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      handleClose();
    }
  }

  function handleBackdropClick(e: MouseEvent) {
    if (e.target === e.currentTarget) {
      handleClose();
    }
  }
</script>

{#if open}
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="backdrop" onclick={handleBackdropClick} onkeydown={handleKeydown}>
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div class="modal" onkeydown={handleKeydown}>
      <h2 class="title">Create Space</h2>

      <form onsubmit={handleSubmit}>
        <label class="label" for="space-name">Name</label>
        <input
          id="space-name"
          class="input"
          type="text"
          bind:value={name}
          placeholder="My space"
          required
        />

        <label class="label" for="space-desc">Description</label>
        <textarea
          id="space-desc"
          class="input textarea"
          bind:value={description}
          placeholder="Optional description..."
          rows="3"
        ></textarea>

        <div class="actions">
          <button type="button" class="btn btn-cancel" onclick={handleClose}>Cancel</button>
          <button type="submit" class="btn btn-create">Create</button>
        </div>
      </form>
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
    padding: 1.5rem;
    width: 100%;
    max-width: 28rem;
    box-shadow: var(--shadow);
  }

  .title {
    font-size: 1.25rem;
    font-weight: 600;
    margin-bottom: 1rem;
  }

  .label {
    display: block;
    font-size: 0.85rem;
    color: var(--text-secondary);
    margin-bottom: 0.25rem;
  }

  .input {
    width: 100%;
    padding: 0.5rem 0.75rem;
    background: var(--input-bg);
    color: var(--text-primary);
    border: 1px solid var(--border);
    border-radius: 0.5rem;
    font-size: 0.9rem;
    margin-bottom: 0.75rem;
    outline: none;
  }

  .input:focus {
    border-color: var(--accent);
  }

  .textarea {
    resize: vertical;
  }

  .actions {
    display: flex;
    justify-content: flex-end;
    gap: 0.5rem;
    margin-top: 0.5rem;
  }

  .btn {
    padding: 0.5rem 1rem;
    border-radius: 0.5rem;
    font-size: 0.9rem;
    border: none;
  }

  .btn-cancel {
    background: var(--bg-tertiary);
    color: var(--text-primary);
  }

  .btn-cancel:hover {
    background: var(--hover);
  }

  .btn-create {
    background: var(--accent);
    color: #fff;
  }

  .btn-create:hover {
    opacity: 0.9;
  }
</style>
