const base = 'https://raw.githubusercontent.com/yuhonas/free-exercise-db/main/';

export type PhotoExercise = { name: string; images: string[]; equipment: string | null };

async function fetchPhotos(): Promise<PhotoExercise[]> {
  const response = await fetch(`${base}dist/exercises.json`, {
    credentials: 'omit', referrerPolicy: 'no-referrer', signal: AbortSignal.timeout(15000),
  });
  if (!response.ok) throw new Error(`Free Exercise DB returned ${response.status}`);
  const entries: PhotoExercise[] = await response.json();
  const catalog = entries.map(({ name, images, equipment }) => ({
    name, equipment,
    images: images.filter(path => /^[\w-]+\/\d+\.jpg$/.test(path)).map(path => `${base}exercises/${path}`),
  })).filter(entry => entry.images.length && entry.name.length <= 100);
  if (!catalog.length) throw new Error('Empty photo catalog');
  return catalog;
}

let catalog: Promise<PhotoExercise[]> | undefined;
export function loadPhotos() {
  catalog ??= fetchPhotos().catch(error => {
    catalog = undefined;
    throw error;
  });
  return catalog;
}

const aliases = new Map(Object.entries({
  'push up': 'pushups', 'push ups': 'pushups', 'pushup': 'pushups',
  'piegamenti sulle braccia': 'pushups', 'flessioni sulle braccia': 'pushups',
  'squat a corpo libero': 'bodyweight squat', 'air squat': 'bodyweight squat',
  'jump squat': 'freehand jump squat', 'squat con salto': 'freehand jump squat',
  'affondi in camminata a corpo libero': 'bodyweight walking lunge',
  'affondi con manubri': 'dumbbell lunges', 'squat con bilanciere': 'barbell squat',
  'stacco da terra con bilanciere': 'barbell deadlift',
  'distensioni su panca piana con manubri': 'dumbbell bench press',
  'alzate laterali con manubri': 'side lateral raise', 'curl con manubri': 'dumbbell bicep curl',
  'trazioni alla sbarra': 'pullups', 'pull ups': 'pullups',
  'ponte per i glutei': 'butt lift (bridge)', 'glute bridge': 'butt lift (bridge)',
  'ponte glutei': 'butt lift (bridge)', 'ponte glutei a una gamba': 'single leg glute bridge',
  'crunch': 'crunches', 'mountain climber': 'mountain climbers', 'jumping jack': 'jumping jacks',
}));

function normalize(name: string) {
  return name.trim().toLowerCase().replace(/[-\s]+/g, ' ');
}

export function findPhotos(entries: PhotoExercise[], name: string) {
  const title = normalize(name);
  const target = aliases.get(title) ?? title;
  const matches = entries.filter(entry => normalize(entry.name) === target);
  return matches.length === 1 ? matches[0] : undefined;
}
