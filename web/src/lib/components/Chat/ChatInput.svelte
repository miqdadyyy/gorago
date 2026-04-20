<script lang="ts">
  let { onsend, disabled = false }: { onsend: (text: string) => void; disabled?: boolean } = $props();

  let text = $state('');
  let textarea: HTMLTextAreaElement | undefined = $state(undefined);

  function autoGrow() {
    if (!textarea) return;
    textarea.style.height = 'auto';
    const lineHeight = parseFloat(getComputedStyle(textarea).lineHeight) || 20;
    const maxHeight = lineHeight * 4;
    textarea.style.height = Math.min(textarea.scrollHeight, maxHeight) + 'px';
  }

  function handleKeydown(e: KeyboardEvent) {
    if (e.key === 'Enter' && !e.shiftKey) {
      e.preventDefault();
      send();
    }
  }

  function send() {
    const trimmed = text.trim();
    if (!trimmed || disabled) return;
    onsend(trimmed);
    text = '';
    if (textarea) {
      textarea.style.height = 'auto';
    }
  }
</script>

<div class="chat-input-container">
  <textarea
    bind:this={textarea}
    bind:value={text}
    oninput={autoGrow}
    onkeydown={handleKeydown}
    placeholder="Type a message..."
    rows={1}
    {disabled}
    class="chat-textarea"
  ></textarea>
  <button class="send-btn" onclick={send} disabled={disabled || text.trim().length === 0}>
    Send
  </button>
</div>

<style>
  .chat-input-container {
    display: flex;
    align-items: flex-end;
    gap: 0.5rem;
    padding: 0.75rem 1rem;
    border-top: 1px solid var(--border);
    background: var(--bg-secondary);
  }

  .chat-textarea {
    flex: 1;
    resize: none;
    border: 1px solid var(--border);
    border-radius: 0.75rem;
    padding: 0.625rem 0.875rem;
    background: var(--input-bg);
    color: var(--text-primary);
    font-size: 0.9375rem;
    line-height: 1.4;
    outline: none;
    overflow-y: auto;
  }

  .chat-textarea:focus {
    border-color: var(--accent);
  }

  .chat-textarea:disabled {
    opacity: 0.5;
    cursor: not-allowed;
  }

  .send-btn {
    padding: 0.625rem 1.25rem;
    border: none;
    border-radius: 0.75rem;
    background: var(--accent);
    color: white;
    font-size: 0.875rem;
    font-weight: 600;
    cursor: pointer;
    transition: opacity 0.15s;
  }

  .send-btn:hover:not(:disabled) {
    opacity: 0.9;
  }

  .send-btn:disabled {
    opacity: 0.4;
    cursor: not-allowed;
  }
</style>
