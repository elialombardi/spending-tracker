import { useState, type DragEvent } from 'react';

export function useSessionDrag(onMove: (from: number, to: number) => void, disabled = false) {
  const [source, setSource] = useState<number | null>(null);
  const [target, setTarget] = useState<number | null>(null);

  function reset() {
    setSource(null);
    setTarget(null);
  }

  function dragProps(index: number) {
    return {
      draggable: !disabled,
      onDragStart(event: DragEvent) {
        if (disabled) return;
        event.dataTransfer.effectAllowed = 'move';
        setSource(index);
      },
      onDragEnd: reset,
      onDragOver(event: DragEvent) {
        if (disabled || source === null) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
        setTarget(index);
      },
      onDragLeave: () => setTarget(null),
      onDrop(event: DragEvent) {
        event.preventDefault();
        if (!disabled && source !== null && source !== index) onMove(source, index);
        reset();
      },
    };
  }

  return { dragProps, source, target };
}
