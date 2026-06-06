import type { Source } from '../types/index.js';

let flyoutOpen = $state(false);
let selectedSource = $state<Source | null>(null);
let activeConversationId = $state<number | null>(null);

export const ui = {
  get flyoutOpen() {
    return flyoutOpen;
  },
  get selectedSource() {
    return selectedSource;
  },
  get activeConversationId() {
    return activeConversationId;
  },
};

export function openFlyout(source: Source) {
  selectedSource = source;
  flyoutOpen = true;
}

export function closeFlyout() {
  selectedSource = null;
  flyoutOpen = false;
}

export function setActiveConversation(id: number | null) {
  activeConversationId = id;
}
