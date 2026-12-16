const api = 'https://wger.de/api/v2/';

export type ExerciseName = { exercise: number; name: string; language: number };
export type Credit = {
  license: number;
  license_author: string;
  author_history?: string[];
  license_title?: string;
  license_object_url?: string;
  license_derivative_source_url?: string;
};
type Translation = ExerciseName & Credit & { description_source?: string };
type Image = Credit & { image: string; is_ai_generated?: boolean };
type Details = {
  id: number;
  translations: Translation[];
  images: Image[];
  equipment: { name: string }[];
  muscles: { name_en: string; name: string }[];
};
type License = { id: number; url: string; short_name: string };

async function request<T>(path: string): Promise<T> {
  const response = await fetch(api + path, {
    credentials: 'omit', referrerPolicy: 'no-referrer', signal: AbortSignal.timeout(15000),
  });
  if (!response.ok) throw new Error(`wger returned ${response.status}`);
  return response.json();
}

async function names(language: number) {
  const entries: ExerciseName[] = [];
  while (true) {
    const page = await request<{ results: ExerciseName[]; next: string | null }>(
      `exercise-translation/?language=${language}&limit=1000&offset=${entries.length}`,
    );
    for (const { exercise, name, language } of page.results) {
      entries.push({ exercise, name, language });
    }
    if (!page.next) return entries;
    if (!page.results.length) throw new Error('Incomplete wger catalog');
  }
}

let catalog: Promise<ExerciseName[]> | undefined;
export function loadCatalog() {
  // Download public names once, never send a user's search or workout to wger.
  catalog ??= Promise.all([names(2), names(13)]).then(pages => pages.flat()).catch(error => {
    catalog = undefined;
    throw error;
  });
  return catalog;
}

function normalize(value: string) {
  return value.trim().toLowerCase().replace(/[-\s]+/g, ' ');
}

export function searchCatalog(entries: ExerciseName[], query: string) {
  const term = normalize(query);
  const words = term.split(' ');
  const exact = new Set<number>();
  const matches = new Map<number, ExerciseName>();
  for (const entry of entries) {
    const name = normalize(entry.name);
    if (name === term) {
      exact.add(entry.exercise);
      matches.set(entry.exercise, entry);
    } else if (!matches.has(entry.exercise) && words.every(word => name.includes(word))) {
      matches.set(entry.exercise, entry);
    }
  }
  const results = [...matches.values()].sort((a, b) =>
    Number(exact.has(b.exercise)) - Number(exact.has(a.exercise)) || a.name.localeCompare(b.name));
  return { results, exact: exact.size === 1 ? results[0] : undefined };
}

let licenses: Promise<License[]> | undefined;
export async function loadExercise(entry: ExerciseName) {
  licenses ??= request<{ results: License[] }>('license/').then(page => page.results).catch(error => {
    licenses = undefined;
    throw error;
  });
  const [info, terms] = await Promise.all([request<Details>(`exerciseinfo/${entry.exercise}/`), licenses]);
  const selected = info.translations.find(t => t.language === entry.language);
  if (info.id !== entry.exercise || selected?.name !== entry.name) throw new Error('Exercise changed');
  const translation = selected.description_source?.trim() ? selected :
    info.translations.find(t => t.language === 2 && t.description_source?.trim());
  return {
    translation, terms,
    images: info.images.filter(image => !image.is_ai_generated && image.image.startsWith('https://wger.de/media/')),
    muscles: info.muscles.map(m => m.name_en || m.name),
    equipment: info.equipment.map(e => e.name),
  };
}
