import { useEffect, useState } from 'react';
import { Alert, Box, Button, Link, Stack, TextField, Typography } from '@mui/material';
import { loadCatalog, loadExercise, searchCatalog, type Credit, type ExerciseName } from '../wger';

type Exercise = Awaited<ReturnType<typeof loadExercise>>;
type Props = { title: string; onSelect?: (name: string) => void };

function Attribution({ item, terms }: { item: Credit; terms: Exercise['terms'] }) {
  const license = terms.find(term => term.id === item.license);
  const authors = [...new Set([item.license_author, ...item.author_history ?? []].filter(Boolean))];
  const source = item.license_object_url || item.license_derivative_source_url;
  return (
    <Typography variant="caption" component="div">
      {[item.license_title, authors.join(', ') || 'wger contributors'].filter(Boolean).join(' · ')} · {' '}
      {license && <Link href={license.url.replace(/^http:/, 'https:')} target="_blank" rel="noreferrer">{license.short_name}</Link>}
      {source?.startsWith('https://') && <> · <Link href={source} target="_blank" rel="noreferrer">Source</Link></>}
    </Typography>
  );
}

function WgerImage({ image, name }: { image: string; name: string }) {
  const [failed, setFailed] = useState(false);
  if (failed) return <Typography>Image unavailable.</Typography>;
  return <Box component="img" alt={`${name} · wger`} src={image} loading="lazy" referrerPolicy="no-referrer"
    sx={{ width: '100%', maxHeight: 300, objectFit: 'contain' }} onError={() => setFailed(true)} />;
}

function Reference({ entry, onSelect }: { entry: ExerciseName; onSelect?: Props['onSelect'] }) {
  const [data, setData] = useState<Exercise>();
  const [failed, setFailed] = useState(false);
  useEffect(() => {
    let current = true;
    loadExercise(entry).then(result => {
      if (current) setData(result);
    }).catch(() => {
      if (current) setFailed(true);
    });
    return () => { current = false; };
  }, [entry]);
  if (failed) return <Alert severity="warning">Could not load this wger exercise. Go back to results and try again.</Alert>;
  if (!data) return <Typography role="status">Loading wger guide...</Typography>;
  const { translation, terms, muscles, equipment } = data;
  const images = data.images.filter(image => terms.some(term => term.id === image.license));
  return (
    <Stack spacing={1}>
      <Link href={`https://wger.de/${entry.language === 13 ? 'it' : 'en'}/exercise/${entry.exercise}/view/`}
        target="_blank" rel="noreferrer" variant="subtitle1">{entry.name} · wger</Link>
      <Typography variant="body2">Community reference. Check the variation and equipment before trying it.</Typography>
      {!!equipment.length && <Typography variant="body2">Equipment: {equipment.join(', ')}</Typography>}
      {!!muscles.length && <Typography variant="body2">Main muscles: {muscles.join(', ')}</Typography>}
      {images.length ? images.map(image => (
        <Box key={image.image}>
          <WgerImage image={image.image} name={entry.name} />
          <Attribution item={image} terms={terms} />
        </Box>
      )) : <Typography variant="body2">No reference image available.</Typography>}
      {translation && terms.some(term => term.id === translation.license) ? (
        <>
          <Typography sx={{ whiteSpace: 'pre-wrap' }}>{translation.description_source}</Typography>
          <Attribution item={translation} terms={terms} />
        </>
      ) : <Typography variant="body2">No written instructions available.</Typography>}
      {onSelect && <Button variant="contained" onClick={() => onSelect(entry.name)}
        disabled={entry.name.length > 100}>Use this timer title</Button>}
    </Stack>
  );
}

export default function WgerLibrary({ title, onSelect }: Props) {
  const [entries, setEntries] = useState<ExerciseName[]>();
  const [query, setQuery] = useState(title);
  const [selected, setSelected] = useState<ExerciseName>();
  const [limit, setLimit] = useState(8);
  const [failed, setFailed] = useState(false);
  const [attempt, setAttempt] = useState(0);
  useEffect(() => {
    let current = true;
    loadCatalog().then(results => {
      if (!current) return;
      setEntries(results);
      setSelected(searchCatalog(results, title).exact);
    }).catch(() => {
      if (current) setFailed(true);
    });
    return () => { current = false; };
  }, [attempt, title]);
  if (failed) return <Alert severity="warning" action={<Button onClick={() => {
    setFailed(false);
    setAttempt(value => value + 1);
  }}>Retry</Button>}>wger library unavailable.</Alert>;
  if (!entries) return <Typography role="status">Loading wger library...</Typography>;
  if (selected) return (
    <Stack spacing={1}>
      <Button onClick={() => setSelected(undefined)}>Back to wger results</Button>
      <Reference entry={selected} onSelect={onSelect} />
    </Stack>
  );
  const { results } = searchCatalog(entries, query);
  return (
    <Stack spacing={1} sx={{ pt: 1 }}>
      <TextField label="Search wger (English or Italian)" value={query} size="small"
        onChange={event => { setQuery(event.target.value); setLimit(8); }} />
      <Typography variant="body2">{results.length
        ? 'Choose the exact variation. Similar names can mean different movements.'
        : 'No results. Try fewer words or another name.'}</Typography>
      {results.slice(0, limit).map(entry => (
        <Button key={entry.exercise} variant="outlined" onClick={() => setSelected(entry)}>{entry.name}</Button>
      ))}
      {results.length > limit && <Button onClick={() => setLimit(limit + 8)}>Show more</Button>}
    </Stack>
  );
}
