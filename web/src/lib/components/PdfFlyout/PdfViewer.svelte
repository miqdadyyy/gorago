<script lang="ts">
  import { renderPdfPage } from '../../utils/pdf.js';

  let {
    url,
    page,
    verbatimText,
    onpagecount,
  }: {
    url: string;
    page: number;
    verbatimText: string;
    onpagecount?: (total: number) => void;
  } = $props();

  let canvas: HTMLCanvasElement | undefined = $state();
  let loading = $state(true);

  $effect(() => {
    // Track dependencies
    const _url = url;
    const _page = page;
    const _canvas = canvas;

    if (!_canvas) return;

    loading = true;

    renderPdfPage(_url, _page, _canvas)
      .then((totalPages) => {
        loading = false;
        onpagecount?.(totalPages);
      })
      .catch(() => {
        loading = false;
      });
  });
</script>

<div class="pdf-viewer">
  <div class="canvas-container">
    {#if loading}
      <div class="loading-overlay">
        <div class="spinner"></div>
      </div>
    {/if}
    <canvas bind:this={canvas}></canvas>
  </div>

  <div class="quote-box">
    <span class="quote-label">Referenced text:</span>
    <p class="quote-text">{verbatimText}</p>
  </div>
</div>

<style>
  .pdf-viewer {
    display: flex;
    flex-direction: column;
    gap: 1rem;
  }

  .canvas-container {
    position: relative;
    display: flex;
    justify-content: center;
    background: var(--bg-tertiary);
    border-radius: 6px;
    overflow: hidden;
  }

  .canvas-container canvas {
    max-width: 100%;
    height: auto;
  }

  .loading-overlay {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--bg-tertiary);
    z-index: 1;
  }

  .spinner {
    width: 32px;
    height: 32px;
    border: 3px solid var(--border);
    border-top-color: var(--accent);
    border-radius: 50%;
    animation: spin 0.8s linear infinite;
  }

  @keyframes spin {
    to {
      transform: rotate(360deg);
    }
  }

  .quote-box {
    background: var(--bg-tertiary);
    border-left: 3px solid var(--accent);
    padding: 0.75rem 1rem;
    border-radius: 0 6px 6px 0;
  }

  .quote-label {
    font-size: 0.75rem;
    font-weight: 600;
    color: var(--text-secondary);
    text-transform: uppercase;
    letter-spacing: 0.03em;
  }

  .quote-text {
    margin: 0.25rem 0 0;
    font-style: italic;
    color: var(--text-secondary);
    font-size: 0.875rem;
    line-height: 1.5;
  }
</style>
