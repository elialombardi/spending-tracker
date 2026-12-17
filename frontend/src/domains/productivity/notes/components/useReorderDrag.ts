import { useState, type DragEvent } from 'react';

export function useReorderDrag<T extends { id: number }, P extends string | number>(
    enabled: boolean,
    placement: (event: DragEvent<HTMLElement>, source: T, target: T) => P | null,
    onMove: (source: T, target: T, position: P) => void,
) {
    const [source, setSource] = useState<T | null>(null);
    const [drop, setDrop] = useState<{ id: number; position: P } | null>(null);

    function clearDrag() {
        setSource(null);
        setDrop(null);
    }

    return {
        drop: enabled ? drop : null,
        rowProps: (item: T) => ({
            draggable: enabled,
            onDragStart: (event: DragEvent<HTMLElement>) => {
                if (!enabled) {
                    event.preventDefault();
                    return;
                }
                event.stopPropagation();
                event.dataTransfer.effectAllowed = 'move';
                event.dataTransfer.setData('text/plain', String(item.id));
                setSource(item);
            },
            onDragEnd: clearDrag,
            onDragOver: (event: DragEvent<HTMLElement>) => {
                if (!enabled || !source || source.id === item.id) return;
                const position = placement(event, source, item);
                if (position === null) return;
                event.preventDefault();
                event.stopPropagation();
                event.dataTransfer.dropEffect = 'move';
                if (drop?.id !== item.id || drop.position !== position) setDrop({ id: item.id, position });
            },
            onDragLeave: (event: DragEvent<HTMLElement>) => {
                if (!(event.relatedTarget instanceof Node) || !event.currentTarget.contains(event.relatedTarget)) {
                    setDrop(null);
                }
            },
            onDrop: (event: DragEvent<HTMLElement>) => {
                if (!enabled || !source || source.id === item.id) return;
                const position = placement(event, source, item);
                if (position === null) return;
                event.preventDefault();
                event.stopPropagation();
                clearDrag();
                onMove(source, item, position);
            },
        }),
    };
}
