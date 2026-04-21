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
  let overlay: HTMLDivElement | undefined = $state();
  let loading = $state(true);
  let errorMsg = $state('');

  $effect(() => {
    const _url = url;
    const _page = page;
    const _canvas = canvas;
    const _overlay = overlay;
    const _verbatim = verbatimText;

    if (!_canvas || !_overlay || !_url) return;

    loading = true;
    errorMsg = '';

    renderPdfPage(_url, _page, _canvas, _overlay, _verbatim)
      .then((result) => {
        loading = false;
        onpagecount?.(result.numPages);
      })
      .catch((err) => {
        if (err?.name === 'RenderingCancelledException') return;
        loading = false;
        errorMsg = err?.message || 'Failed to load PDF';
      });
  });
</script>

<div class="pdf-viewer">
  <div class="canvas-wrapper">
    {#if loading}
      <div class="status-overlay">
        <div class="spinner"></div>
      </div>
    {/if}
    {#if errorMsg}
      <div class="status-overlay error">{errorMsg}</div>
    {/if}
    <canvas bind:this={canvas}></canvas>
    <div class="highlight-overlay" bind:this={overlay}></div>
  </div>
</div>

<style>
  .pdf-viewer {
    display: flex;
    flex-direction: column;
    height: 100%;
  }

  .canvas-wrapper {
    position: relative;
    flex: 1;
    overflow: auto;
    background: var(--bg-tertiary);
    border-radius: 6px;
    display: flex;
    justify-content: center;
  }

  .canvas-wrapper canvas {
    max-width: 100%;
    height: auto;
  }

  .highlight-overlay {
    position: absolute;
    top: 0;
    left: 0;
    pointer-events: none;
  }

  .status-overlay {
    position: absolute;
    inset: 0;
    display: flex;
    align-items: center;
    justify-content: center;
    background: var(--bg-tertiary);
    z-index: 2;
  }

  .status-overlay.error {
    color: #ef4444;
    font-size: 0.85rem;
    padding: 1rem;
    text-align: center;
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
    to { transform: rotate(360deg); }
  }

</style>
