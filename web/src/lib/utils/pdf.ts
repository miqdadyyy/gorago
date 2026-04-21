import * as pdfjsLib from 'pdfjs-dist';
import type { RenderTask, PDFDocumentProxy } from 'pdfjs-dist';
import pdfjsWorker from 'pdfjs-dist/build/pdf.worker.min.mjs?url';

pdfjsLib.GlobalWorkerOptions.workerSrc = pdfjsWorker;

export interface RenderResult {
  numPages: number;
}

// Cache loaded PDFs by URL to avoid re-fetching
const pdfCache = new Map<string, PDFDocumentProxy>();

let currentRenderTask: RenderTask | null = null;
let renderGeneration = 0;

export async function renderPdfPage(
  url: string,
  pageNumber: number,
  canvas: HTMLCanvasElement,
  overlayDiv: HTMLDivElement,
  highlightText: string,
  scale: number = 1.5,
): Promise<RenderResult> {
  // Bump generation so any in-flight call becomes stale
  const generation = ++renderGeneration;

  // Cancel any in-progress canvas render
  if (currentRenderTask) {
    currentRenderTask.cancel();
    currentRenderTask = null;
  }

  let pdf = pdfCache.get(url);
  if (!pdf) {
    pdf = await pdfjsLib.getDocument(url).promise;
    pdfCache.set(url, pdf);
  }

  // Bail out if a newer call started while we were loading the PDF
  if (generation !== renderGeneration) {
    throw { name: 'RenderingCancelledException' };
  }

  const page = await pdf.getPage(pageNumber);

  // Bail out if a newer call started while we were getting the page
  if (generation !== renderGeneration) {
    throw { name: 'RenderingCancelledException' };
  }

  const viewport = page.getViewport({ scale });

  canvas.height = viewport.height;
  canvas.width = viewport.width;

  const ctx = canvas.getContext('2d');
  if (!ctx) throw new Error('Could not get 2d context');

  const renderTask = page.render({ canvasContext: ctx, viewport });
  currentRenderTask = renderTask;

  try {
    await renderTask.promise;
  } catch (err: any) {
    if (err?.name === 'RenderingCancelledException') {
      throw err;
    }
    throw err;
  } finally {
    if (currentRenderTask === renderTask) {
      currentRenderTask = null;
    }
  }

  // Bail out if superseded after render completed
  if (generation !== renderGeneration) return { numPages: pdf.numPages };

  // Clear previous highlights
  overlayDiv.innerHTML = '';
  overlayDiv.style.width = `${viewport.width}px`;
  overlayDiv.style.height = `${viewport.height}px`;

  if (highlightText) {
    const textContent = await page.getTextContent();
    const items = textContent.items.filter((item: any) => 'str' in item && item.str) as any[];
    highlightMatches(overlayDiv, items, viewport, highlightText, scale);
  }

  return { numPages: pdf.numPages };
}

function highlightMatches(
  container: HTMLDivElement,
  items: Array<{ str: string; transform: number[]; height: number; width: number }>,
  viewport: any,
  searchText: string,
  scale: number,
) {
  const normalized = searchText.replace(/\s+/g, ' ').trim().toLowerCase();
  if (!normalized) return;

  let fullText = '';
  const charMap: number[] = [];

  for (let i = 0; i < items.length; i++) {
    for (let c = 0; c < items[i].str.length; c++) {
      charMap.push(i);
      fullText += items[i].str[c];
    }
    charMap.push(i);
    fullText += ' ';
  }

  const lowerFull = fullText.toLowerCase();
  const snippet = normalized.slice(0, 100);
  const matchStart = lowerFull.indexOf(snippet);
  if (matchStart === -1) return;

  const matchEnd = Math.min(matchStart + normalized.length, fullText.length);
  const matchedItems = new Set<number>();
  for (let i = matchStart; i < matchEnd; i++) {
    if (charMap[i] !== undefined) matchedItems.add(charMap[i]);
  }

  let firstRect: HTMLDivElement | null = null;
  for (const idx of matchedItems) {
    const item = items[idx];
    if (!item.str.trim()) continue;

    const tx = pdfjsLib.Util.transform(viewport.transform, item.transform);
    const rect = document.createElement('div');
    rect.style.cssText = `
      position: absolute;
      left: ${tx[4]}px;
      top: ${tx[5] - item.height * scale}px;
      width: ${item.width * scale}px;
      height: ${item.height * scale}px;
      background: rgba(255, 200, 0, 0.4);
      border-radius: 2px;
      pointer-events: none;
      mix-blend-mode: multiply;
    `;
    container.appendChild(rect);
    if (!firstRect) firstRect = rect;
  }

  // Scroll the first highlight into view
  if (firstRect) {
    firstRect.scrollIntoView({ behavior: 'smooth', block: 'center' });
  }
}
