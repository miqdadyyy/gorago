<script lang="ts">
  import type { Source } from '../../types/index.js';
  import { openFlyout } from '../../stores/ui.svelte';

  let { source }: { source: Source } = $props();

  function handleClick() {
    openFlyout(source);
  }
</script>

<button class="source-tag" onclick={handleClick}>
  📄 {source.documentName} p.{source.page}
</button>

<style>
  .source-tag {
    display: inline-flex;
    align-items: center;
    gap: 0.25rem;
    padding: 0.2rem 0.6rem;
    background: var(--accent);
    color: white;
    border: none;
    border-radius: 9999px;
    font-size: 0.75rem;
    cursor: pointer;
    white-space: nowrap;
    transition: opacity 0.15s;
  }

  .source-tag:hover {
    opacity: 0.85;
  }
</style>
