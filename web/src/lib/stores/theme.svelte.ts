const STORAGE_KEY = 'gorago-theme';

function createThemeStore() {
  const stored = localStorage.getItem(STORAGE_KEY);
  let current = $state<'dark' | 'light'>(stored === 'light' ? 'light' : 'dark');

  return {
    get current() {
      return current;
    },
    toggle() {
      current = current === 'dark' ? 'light' : 'dark';
      localStorage.setItem(STORAGE_KEY, current);
      document.documentElement.setAttribute('data-theme', current);
    },
    init() {
      document.documentElement.setAttribute('data-theme', current);
    },
  };
}

export const theme = createThemeStore();
