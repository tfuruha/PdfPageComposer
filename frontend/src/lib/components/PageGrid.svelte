<script lang="ts">
  import {onDestroy, onMount, untrack} from 'svelte';
  import {editorStore} from '../state/editorStore';
  import {getSourceAccentColor} from '../types';
  import PageCard from './PageCard.svelte';

  interface Props {
    onInsertPDFAt: (index: number) => void;
  }

  let {onInsertPDFAt}: Props = $props();

  let workspaceElement: HTMLElement | null = null;
  let draggedIds = $state.raw<string[]>([]);
  let dropTargetIndex = $state<number | null>(null);
  let autoScrollRafId: number | null = null;
  let autoScrollSpeed = 0;

  const GRID_MIN_WIDTH = {
    small: '175px',
    medium: '250px',
    large: '400px',
  } as const;

  // ドラッグ中に Undo や削除でページ配列が変わった場合、残留状態を安全に解除する
  $effect(() => {
    if (draggedIds.length > 0) {
      const existingIds = new Set($editorStore.pages.map((p) => p.id));
      if (draggedIds.some((id) => !existingIds.has(id))) {
        untrack(() => handleDragEnd());
      }
    }
  });

  function startAutoScroll(): void {
    if (autoScrollRafId !== null) {
      return;
    }
    const step = () => {
      if (workspaceElement && autoScrollSpeed !== 0) {
        workspaceElement.scrollTop += autoScrollSpeed;
        autoScrollRafId = requestAnimationFrame(step);
      } else {
        autoScrollRafId = null;
      }
    };
    autoScrollRafId = requestAnimationFrame(step);
  }

  function stopAutoScroll(): void {
    if (autoScrollRafId !== null) {
      cancelAnimationFrame(autoScrollRafId);
      autoScrollRafId = null;
    }
    autoScrollSpeed = 0;
  }

  function handleWorkspaceDragOver(event: DragEvent): void {
    event.preventDefault();
    if (!workspaceElement || draggedIds.length === 0) {
      return;
    }

    const rect = workspaceElement.getBoundingClientRect();
    const threshold = 70;
    const topZone = rect.top + threshold;
    const bottomZone = rect.bottom - threshold;

    if (event.clientY < topZone) {
      const factor = Math.max(0, 1 - (event.clientY - rect.top) / threshold);
      autoScrollSpeed = -Math.round(4 + factor * 16);
      startAutoScroll();
    } else if (event.clientY > bottomZone) {
      const factor = Math.max(0, (event.clientY - bottomZone) / threshold);
      autoScrollSpeed = Math.round(4 + factor * 16);
      startAutoScroll();
    } else {
      autoScrollSpeed = 0;
    }
  }

  function handleDragStartCard(event: DragEvent, pageId: string): void {
    if ($editorStore.isBusy) {
      event.preventDefault();
      return;
    }
    const currentSelected = $editorStore.selectedIds;
    if (currentSelected.includes(pageId)) {
      draggedIds = [...currentSelected];
    } else {
      editorStore.selectPage(pageId, 'single');
      draggedIds = [pageId];
    }

    if (event.dataTransfer) {
      event.dataTransfer.effectAllowed = 'move';
      event.dataTransfer.setData('text/plain', draggedIds.join(','));
    }
  }

  function handleDragOverSlot(event: DragEvent, index: number): void {
    if (draggedIds.length === 0) {
      return;
    }
    event.preventDefault();
    if (event.dataTransfer) {
      event.dataTransfer.dropEffect = 'move';
    }
    dropTargetIndex = index;
  }

  function handleDragOverCard(event: DragEvent, index: number): void {
    if (draggedIds.length === 0) {
      return;
    }
    event.preventDefault();
    const target = event.currentTarget as HTMLElement;
    const rect = target.getBoundingClientRect();
    const midpoint = rect.left + rect.width / 2;
    dropTargetIndex = event.clientX < midpoint ? index : index + 1;
  }

  function handleDrop(event: DragEvent): void {
    event.preventDefault();
    stopAutoScroll();
    if (!$editorStore.isBusy && draggedIds.length > 0 && dropTargetIndex !== null) {
      editorStore.movePages(draggedIds, dropTargetIndex);
    }
    draggedIds = [];
    dropTargetIndex = null;
  }

  function handleDragEnd(): void {
    stopAutoScroll();
    draggedIds = [];
    dropTargetIndex = null;
  }

  onMount(() => {
    window.addEventListener('blur', handleDragEnd);
  });

  onDestroy(() => {
    window.removeEventListener('blur', handleDragEnd);
    stopAutoScroll();
  });
</script>

<!-- svelte-ignore a11y_no_static_element_interactions -->
<div
  bind:this={workspaceElement}
  class="grid-workspace"
  ondragover={handleWorkspaceDragOver}
  ondrop={handleDrop}
  ondragend={handleDragEnd}
>
  <div
    class="page-grid"
    style={`--card-min-width: ${GRID_MIN_WIDTH[$editorStore.thumbnailSize]}`}
  >
    {#each $editorStore.pages as page, index (page.id)}
      {const prev = $derived(index > 0 ? $editorStore.pages[index - 1] : null)}
      {const isDiscontinuous = $derived(
        prev !== null && prev.sourceId === page.sourceId && page.originalPage !== prev.originalPage + 1,
      )}
      {const prevPageNumber = $derived(prev ? prev.originalPage : null)}
      {const sourceAccentColor = $derived(getSourceAccentColor(page.sourceId))}

      <div
        class={[
          'card-slot-wrapper',
          {
            'drop-before': dropTargetIndex === index,
            'drop-after': dropTargetIndex === index + 1 && index === $editorStore.pages.length - 1,
          },
        ]}
        ondragover={(e) => handleDragOverCard(e, index)}
      >
        <button
          type="button"
          class="insert-slot-btn left"
          disabled={$editorStore.isBusy}
          title={`ページ ${index + 1} の前に別のPDFを挿入`}
          onclick={(e) => {
            e.stopPropagation();
            onInsertPDFAt(index);
          }}
          ondragover={(e) => {
            e.stopPropagation();
            handleDragOverSlot(e, index);
          }}
        >
          ＋
        </button>

        <PageCard
          {page}
          outputPageNumber={index + 1}
          isSelected={$editorStore.selectedIds.includes(page.id)}
          isCut={$editorStore.cutPageIds.includes(page.id)}
          isFocused={$editorStore.focusPageId === page.id}
          isBusy={$editorStore.isBusy}
          thumbnailSize={$editorStore.thumbnailSize}
          {sourceAccentColor}
          {isDiscontinuous}
          {prevPageNumber}
          onSelect={(id, mode) => editorStore.selectPage(id, mode)}
          onPreview={(id) => editorStore.openPreview(id)}
          onRotate={(id, delta) => {
            if (!$editorStore.isBusy) {
              editorStore.rotatePages([id], delta);
            }
          }}
          onDragStartCard={handleDragStartCard}
        />

        {#if index === $editorStore.pages.length - 1}
          <button
            type="button"
            class="insert-slot-btn right"
            disabled={$editorStore.isBusy}
            title="末尾に別のPDFを挿入"
            onclick={(e) => {
              e.stopPropagation();
              onInsertPDFAt(index + 1);
            }}
            ondragover={(e) => {
              e.stopPropagation();
              handleDragOverSlot(e, index + 1);
            }}
          >
            ＋
          </button>
        {/if}
      </div>
    {/each}
  </div>
</div>

<style>
  .grid-workspace {
    flex: 1;
    overflow-y: auto;
    padding: 1.25rem 1.5rem 2.5rem;
    scroll-behavior: auto;
  }

  .page-grid {
    display: grid;
    grid-template-columns: repeat(auto-fill, minmax(var(--card-min-width, 250px), 1fr));
    gap: 1.2rem;
    align-items: start;
  }

  .card-slot-wrapper {
    position: relative;
    padding: 0 0.2rem;
  }

  .card-slot-wrapper.drop-before::before,
  .card-slot-wrapper.drop-after::after {
    content: '';
    position: absolute;
    top: 0;
    bottom: 0;
    width: 4px;
    background: var(--accent-color);
    border-radius: 4px;
    z-index: 5;
  }

  .card-slot-wrapper.drop-before::before {
    left: -6px;
  }

  .card-slot-wrapper.drop-after::after {
    right: -6px;
  }

  .insert-slot-btn {
    position: absolute;
    top: 50%;
    transform: translateY(-50%);
    width: 24px;
    height: 24px;
    border-radius: 999px;
    border: 1px solid var(--accent-color);
    background: var(--surface-bg);
    color: var(--accent-color);
    font-weight: 700;
    font-size: 0.85rem;
    line-height: 1;
    display: flex;
    align-items: center;
    justify-content: center;
    cursor: pointer;
    opacity: 0;
    transition:
      opacity 0.15s ease,
      background 0.15s ease,
      color 0.15s ease;
    z-index: 4;
    box-shadow: 0 2px 6px rgba(15, 23, 42, 0.15);
  }

  .insert-slot-btn.left {
    left: -12px;
  }

  .insert-slot-btn.right {
    right: -12px;
  }

  .card-slot-wrapper:hover .insert-slot-btn,
  .insert-slot-btn:focus-visible {
    opacity: 1;
  }

  .insert-slot-btn:hover {
    background: var(--accent-color);
    color: #ffffff;
  }
</style>
