<script lang="ts">
  import { onMount } from 'svelte';
  import { theme } from './lib/stores/theme.svelte';
  import ThemeToggle from './lib/components/ThemeToggle.svelte';
  import SpaceManager from './lib/components/SpaceManager/SpaceManager.svelte';
  import ChatView from './lib/components/Chat/ChatView.svelte';
  import { spaces } from './lib/stores/spaces.svelte.js';

  let currentHash = $state(window.location.hash || '#/');

  function parseRoute(hash: string): { view: 'spaces' | 'chat'; spaceId?: number } {
    const match = hash.match(/^#\/space\/(\d+)$/);
    if (match) {
      return { view: 'chat', spaceId: Number(match[1]) };
    }
    return { view: 'spaces' };
  }

  let route = $derived(parseRoute(currentHash));

  function onHashChange() {
    currentHash = window.location.hash || '#/';
  }

  onMount(() => {
    theme.init();

    if (!window.location.hash) {
      window.location.hash = '#/';
    }

    // pre-fetch spaces on init
    spaces.fetchSpaces();

    window.addEventListener('hashchange', onHashChange);
    return () => window.removeEventListener('hashchange', onHashChange);
  });
</script>

<div class="app">
  <header class="header">
    <h1 class="app-name">Gorago</h1>
    <ThemeToggle />
  </header>

  <main class="main">
    {#if route.view === 'chat' && route.spaceId}
      <ChatView spaceId={route.spaceId} />
    {:else}
      <SpaceManager />
    {/if}
  </main>
</div>

<style>
  .app {
    display: flex;
    flex-direction: column;
    height: 100vh;
  }

  .header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 0.75rem 1rem;
    background: var(--bg-secondary);
    border-bottom: 1px solid var(--border);
  }

  .app-name {
    font-size: 1.25rem;
    font-weight: 700;
    color: var(--accent);
  }

  .main {
    flex: 1;
    overflow: auto;
  }
</style>
