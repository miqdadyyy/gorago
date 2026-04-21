import { marked } from 'marked';

// Wrap marked.parse in a plain function so Svelte's $derived
// doesn't proxy the `marked` object (which uses private fields
// and breaks under Proxy access).
export function parseMarkdown(content: string): string {
  return marked.parse(content, { async: false }) as string;
}
