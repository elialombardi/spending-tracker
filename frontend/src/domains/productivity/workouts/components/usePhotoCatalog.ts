import { useEffect, useState } from 'react';
import { loadPhotos, type PhotoExercise } from '../exercisePhotos';

export function usePhotoCatalog(enabled = true) {
  const [photos, setPhotos] = useState<PhotoExercise[]>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    if (!enabled) return;
    let current = true;
    loadPhotos().then(entries => {
      if (current) {
        setPhotos(entries);
        setFailed(false);
      }
    }).catch(() => {
      if (current) setFailed(true);
    });
    return () => { current = false; };
  }, [enabled]);
  return { photos, failed };
}
