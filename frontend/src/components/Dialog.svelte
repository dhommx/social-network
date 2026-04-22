<script>
  import { dialogStore, closeDialog } from "../stores/dialogStore.js";

  $: if ($dialogStore.isOpen) {
    document.documentElement.style.overflow = "hidden";
  } else {
    document.documentElement.style.overflow = "";
  }

  function handleConfirm() {
    $dialogStore.confirmCallback?.();
    closeDialog();
  }

  function handleCancel() {
    $dialogStore.cancelCallback?.();
    closeDialog();
  }

  function handleKeydown(e) {
    if (e.key === "Enter" && $dialogStore.type === "alert") {
      handleConfirm();
    } else if (e.key === "Escape") {
      handleCancel();
    }
  }
</script>

{#if $dialogStore.isOpen}
  <div class="dialog-backdrop" on:click={handleCancel} role="presentation">
    <div class="dialog-modal" on:click|stopPropagation on:keydown={handleKeydown}>
      {#if $dialogStore.title}
        <div class="dialog-header">
          <h2 class="dialog-title">{$dialogStore.title}</h2>
          <button class="dialog-close" on:click={handleCancel} aria-label="Close">✕</button>
        </div>
      {/if}

      <div class="dialog-body">
        <p class="dialog-message">{$dialogStore.message}</p>
      </div>

      <div class="dialog-actions">
        {#if $dialogStore.type === "confirm"}
          <button class="dialog-btn dialog-btn-cancel" on:click={handleCancel}>
            Cancel
          </button>
        {/if}
        <button
          class="dialog-btn dialog-btn-confirm"
          on:click={handleConfirm}
          autofocus={$dialogStore.type === "alert"}
        >
          {$dialogStore.type === "alert" ? "OK" : "Confirm"}
        </button>
      </div>
    </div>
  </div>
{/if}

<style>
  .dialog-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.58);
    backdrop-filter: blur(6px);
    -webkit-backdrop-filter: blur(6px);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 1000;
    animation: fade-in 0.18s ease-out;
  }

  .dialog-modal {
    background: var(--glass-bg);
    border: 1px solid var(--glass-border);
    border-radius: var(--radius-lg);
    box-shadow: var(--shadow-xl);
    max-width: 420px;
    width: 90vw;
    max-height: 85vh;
    overflow-y: auto;
    animation: rise-in 0.24s ease-out;
  }

  .dialog-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 20px 24px;
    border-bottom: 1px solid var(--border-subtle);
  }

  .dialog-title {
    margin: 0;
    font-size: 17px;
    font-weight: 700;
    color: var(--text);
    letter-spacing: -0.01em;
  }

  .dialog-close {
    background: none;
    border: none;
    color: var(--muted);
    font-size: 20px;
    cursor: pointer;
    padding: 4px 8px;
    transition: color 0.15s, background 0.15s;
    border-radius: 6px;
    display: flex;
    align-items: center;
    justify-content: center;
  }

  .dialog-close:hover {
    color: var(--text);
    background: var(--surface);
  }

  .dialog-body {
    padding: 20px 24px;
  }

  .dialog-message {
    margin: 0;
    font-size: 15px;
    line-height: 1.6;
    color: var(--text-2);
    word-break: break-word;
  }

  .dialog-actions {
    display: flex;
    gap: 10px;
    justify-content: flex-end;
    padding: 16px 24px;
    border-top: 1px solid var(--border-subtle);
  }

  .dialog-btn {
    padding: 9px 18px;
    border-radius: 8px;
    font-size: 13px;
    font-weight: 600;
    letter-spacing: 0.03em;
    cursor: pointer;
    border: 1px solid transparent;
    transition: all 0.18s;
    text-transform: uppercase;
  }

  .dialog-btn-cancel {
    background: var(--surface);
    color: var(--text);
    border-color: var(--border);
  }

  .dialog-btn-cancel:hover {
    background: var(--surface-2);
    border-color: var(--border-strong);
  }

  .dialog-btn-confirm {
    background: linear-gradient(135deg, var(--primary-strong), var(--primary));
    color: var(--primary-btn-text);
    border-color: transparent;
    min-width: 100px;
  }

  .dialog-btn-confirm:hover {
    box-shadow: 0 4px 14px var(--primary-glow);
    transform: translateY(-1px);
  }

  .dialog-btn-confirm:active {
    transform: translateY(0);
  }

  @keyframes fade-in {
    from {
      opacity: 0;
    }
    to {
      opacity: 1;
    }
  }

  @keyframes rise-in {
    from {
      opacity: 0;
      transform: translateY(20px);
    }
    to {
      opacity: 1;
      transform: translateY(0);
    }
  }
</style>
