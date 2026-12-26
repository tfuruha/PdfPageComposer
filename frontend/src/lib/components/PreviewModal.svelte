<script lang="ts">
  import {onDestroy, tick, untrack} from 'svelte';
  import {cancelCanvasRender, renderPageToCanvas} from '../pdf/pdfRenderer';
  import {editorStore} from '../state/editorStore';
  import {getSourceAccentColor, type PageItem} from '../types';

  let dialogElement = $state<HTMLElement | null>(null);
  let canvasElement = $state<HTMLCanvasElement | null>(null);
  let zoomPercent = $state(100);
  let isRendering = $state(false);
  let renderError = $state<string | null>(null);
  let modalRenderSeq = 0;
  let wasOpen = false;

  const currentIndex = $derived($editorStore.pages.findIndex((p) => p.id === $editorStore.previewPageId));
  const currentPage = $derived(
    (currentIndex >= 0 ? $editorStore.pages[currentIndex] : null) as PageItem | null,
  );
  const hasPrev = $derived(currentIndex > 0);
  const hasNext = $derived(currentIndex >= 0 && currentIndex < $editorStore.pages.length - 1);
  const accentColor = $derived(currentPage ? getSourceAccentColor(currentPage.sourceId) : '#2563eb');

  $effect(() => {
    if (currentPage && !wasOpen) {
      wasOpen = true;
      void tick().then(() => {
        dialogElement?.focus();
      });
    } else if (!currentPage && wasOpen) {
      wasOpen = false;
      modalRenderSeq += 1;
    }
  });

  $effect(() => {
    const canvas = canvasElement;
    const page = currentPage;
    const zoom = zoomPercent;
    if (canvas && page && zoom) {
      untrack(() => {
        void drawModalPreview(page, zoom);
      });
    }
  });

  async function drawModalPreview(page: PageItem, zoom: number): Promise<void> {
    if (!canvasElement) {
      return;
    }
    const currentSeq = ++modalRenderSeq;
    isRendering = true;
    renderError = null;
    try {
      const baseWidth = Math.round((720 * zoom) / 100);
      await renderPageToCanvas({
        canvas: canvasElement,
        sourceId: page.sourceId,
        pageNumber: page.originalPage,
        rotation: page.rotation,
        targetWidth: baseWidth,
      });
    } catch (err: unknown) {
      if (currentSeq === modalRenderSeq) {
        renderError = err instanceof Error ? err.message : 'プレビューの描画に失敗しました';
      }
    } finally {
      if (currentSeq === modalRenderSeq) {
        isRendering = false;
      }
    }
  }

  function goPrev(): void {
    if (hasPrev) {
      editorStore.stepPreview(-1);
    }
  }

  function goNext(): void {
    if (hasNext) {
      editorStore.stepPreview(1);
    }
  }

  onDestroy(() => {
    modalRenderSeq += 1;
    if (canvasElement) {
      cancelCanvasRender(canvasElement);
    }
  });
</script>

{#if currentPage}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-backdrop" onclick={() => editorStore.closePreview()}>
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_noninteractive_element_interactions -->
    <div
      bind:this={dialogElement}
      class="modal-dialog"
      onclick={(e) => e.stopPropagation()}
      role="dialog"
      aria-modal="true"
      tabindex="-1"
    >
      <header class="modal-header">
        <div class="modal-title">
          <div class="title-top">
            <span class="seq-badge">結合後 #{currentIndex + 1} / {$editorStore.pages.length}</span>
            <span class="source-tag">
              <span class="source-color-dot" style={`background-color: ${accentColor}`}></span>
              {currentPage.sourceName} <strong class="orig-p">p.{currentPage.originalPage}</strong>
            </span>
            {#if currentPage.rotation !== 0}
              <span class="rotation-pill">回転 {currentPage.rotation}°</span>
            {/if}
          </div>
        </div>

        <div class="modal-controls">
          <button
            type="button"
            class="btn btn-icon"
            onclick={goPrev}
            disabled={!hasPrev}
            title="前のページ (←)"
          >
            ◀ 前へ
          </button>
          <button
            type="button"
            class="btn btn-icon"
            onclick={goNext}
            disabled={!hasNext}
            title="次のページ (→)"
          >
            次へ ▶
          </button>

          <span class="divider"></span>

          <button
            type="button"
            class="btn btn-icon"
            onclick={() => (zoomPercent = Math.max(50, zoomPercent - 25))}
            title="縮小"
          >
            －
          </button>
          <span class="zoom-label">{zoomPercent}%</span>
          <button
            type="button"
            class="btn btn-icon"
            onclick={() => (zoomPercent = Math.min(200, zoomPercent + 25))}
            title="拡大"
          >
            ＋
          </button>

          <span class="divider"></span>

          <button
            type="button"
            class="btn btn-icon"
            disabled={$editorStore.isBusy}
            onclick={() => editorStore.rotatePages([currentPage.id], -90)}
            title="左に90度回転 (Shift+R / L)"
          >
            ⟲ 左90°
          </button>
          <button
            type="button"
            class="btn btn-icon"
            disabled={$editorStore.isBusy}
            onclick={() => editorStore.rotatePages([currentPage.id], 90)}
            title="右に90度回転 (R)"
          >
            ⟳ 右90°
          </button>
          <button
            type="button"
            class="btn btn-danger-outline"
            disabled={$editorStore.isBusy}
            onclick={() => editorStore.deletePages([currentPage.id])}
            title="このページを削除 (Delete)"
          >
            🗑 削除
          </button>

          <button
            type="button"
            class="btn btn-secondary"
            onclick={() => editorStore.closePreview()}
            title="閉じる (Esc または Space)"
          >
            閉じる ✕
          </button>
        </div>
      </header>

      <div class="modal-body">
        <canvas bind:this={canvasElement} class="preview-canvas"></canvas>
        {#if renderError}
          <div class="modal-error">{renderError}</div>
        {:else if isRendering}
          <div class="modal-loading">高解像度プレビューを描画中...</div>
        {/if}
      </div>
    </div>
  </div>
{/if}

<style>
  .modal-backdrop {
    position: fixed;
    inset: 0;
    background: rgba(15, 23, 42, 0.65);
    display: flex;
    align-items: center;
    justify-content: center;
    padding: 1.5rem;
    z-index: 100;
  }

  .modal-dialog {
    background: var(--surface-bg);
    border-radius: 12px;
    width: min(1060px, 95vw);
    height: min(88vh, 920px);
    display: flex;
    flex-direction: column;
    overflow: hidden;
    box-shadow: 0 20px 50px rgba(15, 23, 42, 0.35);
  }

  .modal-header {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    justify-content: space-between;
    gap: 0.75rem;
    padding: 0.75rem 1rem;
    border-bottom: 1px solid var(--border-color);
    background: var(--surface-bg);
  }

  .modal-title {
    display: flex;
    align-items: center;
  }

  .title-top {
    display: flex;
    align-items: center;
    flex-wrap: wrap;
    gap: 0.5rem;
  }

  .seq-badge {
    font-weight: 700;
    font-size: 0.92rem;
    color: var(--text-primary);
    background: var(--subtle-bg);
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
  }

  .source-tag {
    display: flex;
    align-items: center;
    gap: 0.35rem;
    font-size: 0.8rem;
    color: var(--text-secondary);
    background: #f1f5f9;
    padding: 0.15rem 0.5rem;
    border-radius: 6px;
    border: 1px solid var(--border-color);
  }

  .source-color-dot {
    width: 8px;
    height: 8px;
    border-radius: 999px;
    flex-shrink: 0;
  }

  .orig-p {
    color: var(--text-primary);
  }

  .rotation-pill {
    font-size: 0.75rem;
    font-weight: 600;
    background: rgba(15, 23, 42, 0.8);
    color: #ffffff;
    padding: 0.15rem 0.45rem;
    border-radius: 4px;
  }

  .modal-controls {
    display: flex;
    flex-wrap: wrap;
    align-items: center;
    gap: 0.35rem;
  }

  .divider {
    width: 1px;
    height: 20px;
    background: var(--border-color);
    margin: 0 0.2rem;
  }

  .zoom-label {
    font-size: 0.8rem;
    min-width: 3rem;
    text-align: center;
    color: var(--text-secondary);
  }

  .modal-body {
    position: relative;
    flex: 1;
    overflow: auto;
    background: #334155;
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 1.5rem;
  }

  .preview-canvas {
    display: block;
    background: #ffffff;
    box-shadow: 0 6px 24px rgba(0, 0, 0, 0.35);
    margin: auto;
  }

  .modal-loading,
  .modal-error {
    position: absolute;
    top: 1rem;
    right: 1rem;
    background: rgba(15, 23, 42, 0.82);
    color: #ffffff;
    padding: 0.4rem 0.75rem;
    border-radius: 6px;
    font-size: 0.8rem;
  }

  .modal-error {
    background: var(--danger-color);
  }
</style>
