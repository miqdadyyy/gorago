<script lang="ts">
  import { theme } from '../stores/theme.svelte';
</script>

<button class="theme-toggle" onclick={() => theme.toggle()} aria-label="Toggle theme">
  {theme.current === 'dark' ? '\u2600\uFE0F' : '\uD83C\uDF19'}
</button>

<style>
  .theme-toggle {
    background: none;
    border: none;
    font-size: 1.25rem;
    padding: 0.25rem 0.5rem;
    border-radius: 0.375rem;
    line-height: 1;
    transition: background 0.15s ease;
  }

  .theme-toggle:hover {
    background: var(--hover);
  }
</style>
