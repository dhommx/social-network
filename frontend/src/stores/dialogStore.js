import { writable } from 'svelte/store';

export const dialogStore = writable({
  isOpen: false,
  type: 'alert', // 'alert' | 'confirm'
  title: '',
  message: '',
  confirmCallback: null,
  cancelCallback: null,
});

export function showAlert(message, title = 'Message') {
  dialogStore.set({
    isOpen: true,
    type: 'alert',
    title,
    message,
    confirmCallback: null,
    cancelCallback: null,
  });
}

export function showConfirm(message, onConfirm, onCancel = null, title = 'Confirm') {
  return new Promise((resolve) => {
    dialogStore.set({
      isOpen: true,
      type: 'confirm',
      title,
      message,
      confirmCallback: () => {
        onConfirm?.();
        resolve(true);
      },
      cancelCallback: () => {
        onCancel?.();
        resolve(false);
      },
    });
  });
}

export function closeDialog() {
  dialogStore.set({
    isOpen: false,
    type: 'alert',
    title: '',
    message: '',
    confirmCallback: null,
    cancelCallback: null,
  });
}
