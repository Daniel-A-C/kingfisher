declare module 'svelte/elements' {
  interface HTMLDialogAttributes<T extends EventTarget = HTMLDialogElement> {
    closedby?: 'any' | 'closerequest' | 'none';
  }
  interface HTMLInputAttributes<T extends EventTarget = HTMLInputElement> {
    switch?: boolean | '';
  }
}

export {};
