import type { Timer } from './types';

const strength = 'https://www.nhs.uk/live-well/exercise/strength-exercises/';
const ace = 'https://www.acefitness.org/resources/everyone/exercise-library/';

const standing = 'M52 22V60L52 103H64M52 30V56';
const guides = [
  {
    name: 'March in place',
    aliases: ['marching in place', 'march on the spot', 'marcia sul posto'],
    source: 'https://www.nhs.uk/live-well/exercise/how-to-warm-up-before-exercising/',
    start: standing,
    heads: [[52, 13], [52, 13]],
    finish: 'M52 22V60L52 103H64M52 60L78 65V88H89M52 30L60 45L77 37M52 30L36 47L44 57',
    instructions: [
      'Stand tall with enough clear space to step.',
      'Lift one foot, set it down gently, then switch sides. Swing your bent arms naturally.',
      'Keep the steps small enough to stay balanced. There is no need to lift your knees high.',
    ],
  },
  {
    name: 'Bodyweight squat',
    aliases: ['squat', 'squats', 'bodyweight squats', 'air squat', 'air squats', 'squat a corpo libero'],
    source: `${ace}135/bodyweight-squat/`,
    start: standing,
    heads: [[52, 13], [59, 32]],
    finish: 'M54 40L34 73L64 76L52 103H64M50 47H92',
    instructions: [
      'Stand with feet just wider than your hips, toes slightly out. Keep your feet planted.',
      'Bend at the hips and knees, sitting back and down. Keep knees tracking in the direction of your toes.',
      'Stop before your heels lift or your back rounds. Press through your feet to stand.',
    ],
  },
  {
    name: 'Push-up',
    aliases: ['push-ups', 'pushup', 'pushups', 'press-up', 'press-ups', 'piegamenti sulle braccia'],
    source: `${ace}41/push-up/`,
    start: 'M91 66L13 96L17 103M85 69V103H96',
    heads: [[100, 63], [100, 85]],
    finish: 'M91 86L13 96L17 103M85 87L67 94L85 103H96',
    instructions: [
      'Start on hands and toes with shoulders over hands. Look down, keeping your head in line with your back.',
      'Bend your elbows and lower your chest and hips together. Do not reach down with your chin.',
      'Press back up as one unit. Stop if your hips sag or you cannot control the movement.',
    ],
  },
  {
    name: 'Forearm plank',
    aliases: ['front plank', 'plank sugli avambracci'],
    source: `${ace}32/front-plank/`,
    start: 'M86 83L36 99L13 96L17 103M79 85V103H104',
    heads: [[95, 80], [95, 78]],
    finish: 'M86 80L13 96L17 103M79 82V103H104',
    instructions: [
      'Set your forearms on the floor with elbows beneath shoulders. Start with knees down.',
      'Brace gently and lift onto your toes. Keep head, trunk and legs in line, looking down.',
      'Keep breathing. Lower your knees if your hips sag, your back hurts or you lose control.',
    ],
  },
  {
    name: 'Wall push-up',
    aliases: ['wall push-ups', 'wall press-up', 'wall press-ups', 'piegamenti al muro'],
    source: strength,
    start: 'M52 22V60L52 103H64M52 32H97V24',
    heads: [[52, 13], [82, 20]],
    finish: 'M79 29L52 103H64M77 35L72 51L97 32V24',
    prop: 'M101 10V106',
    instructions: [
      'Face a solid wall at arm’s length. Put your palms against it at chest height, fingers up.',
      'Bend your elbows close to your sides. Lean toward the wall as one unit, without leading with your head.',
      'Push gently back to the starting position.',
    ],
  },
  {
    name: 'Sit-to-stand',
    aliases: ['chair sit to stand', 'alzarsi dalla sedia'],
    source: strength,
    start: 'M42 30L33 70H64L64 103H76M40 39L68 60',
    heads: [[44, 21], [64, 13]],
    finish: 'M64 22V60L64 103H76M64 30V56',
    prop: 'M10 39V104M10 75H46V104',
    instructions: [
      'Sit near the front of a stable, non-rolling chair. Place both feet flat, hip-width apart.',
      'Lean forward slightly and use your legs to rise slowly, looking ahead.',
      'Reach your hips back toward the chair and sit down under control.',
    ],
  },
  {
    name: 'Supported calf raise',
    aliases: ['supported calf raises', 'calf raises with chair'],
    source: strength,
    start: 'M52 29V64L52 103H66M52 35L86 54',
    heads: [[52, 20], [52, 13]],
    finish: 'M52 22V57L52 96L66 103M52 28L86 54',
    prop: 'M88 58V104M88 78H110V104',
    instructions: [
      'Stand behind a stable, non-rolling chair. Hold the back for balance.',
      'Slowly lift both heels, keeping the balls of your feet on the floor.',
      'Lower both heels gently. Keep the movement small and controlled.',
    ],
  },
];

export const exerciseNames = guides.map(guide => guide.name);

function normalize(name: string) {
  return name.trim().toLowerCase().replace(/[-\s]+/g, ' ');
}

export function findGuide(name: string) {
  const title = normalize(name);
  return guides.find(guide => [guide.name, ...guide.aliases].some(alias => normalize(alias) === title));
}

export function needsGuide(timer: Timer) {
  return !!(timer.description || timer.imageUrl) || !['rest', 'recovery', 'riposo', 'recupero'].includes(normalize(timer.name));
}

export function validImageUrl(value: string) {
  return value.startsWith('https://') && URL.canParse(value) && !!new URL(value).hostname;
}
