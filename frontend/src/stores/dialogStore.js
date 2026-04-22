import { writable } from 'svelte/store';

export const dialogStore = writable({
  isOpen: false,
  type: 'alert', // 'alert' | 'confirm'
  title: '',
  message: '',
  confirmText: 'Confirm',
  cancelText: 'Cancel',
  confirmVariant: 'primary', // 'primary' | 'danger'
  contextName: '',
  contextAvatar: '',
  confirmCallback: null,
  cancelCallback: null,
});

export function showAlert(message, title = 'Message') {
  dialogStore.set({
    isOpen: true,
    type: 'alert',
    title,
    message,
    confirmText: 'OK',
    cancelText: 'Cancel',
    confirmVariant: 'primary',
    contextName: '',
    contextAvatar: '',
    confirmCallback: null,
    cancelCallback: null,
  });
}

export function showConfirm(message, onConfirm, onCancel = null, title = 'Confirm', options = {}) {
  return new Promise((resolve) => {
    dialogStore.set({
      isOpen: true,
      type: 'confirm',
      title,
      message,
      confirmText: options.confirmText || 'Confirm',
      cancelText: options.cancelText || 'Cancel',
      confirmVariant: options.confirmVariant || 'primary',
      contextName: options.contextName || '',
      contextAvatar: options.contextAvatar || '',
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
    confirmText: 'Confirm',
    cancelText: 'Cancel',
    confirmVariant: 'primary',
    contextName: '',
    contextAvatar: '',
    confirmCallback: null,
    cancelCallback: null,
  });
}
