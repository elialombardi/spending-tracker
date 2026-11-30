import { useState, type FormEvent } from 'react'
import { Alert, Button, LinearProgress, Paper, Stack, TextField, Typography } from '@mui/material'
import { baseApi } from '../../../shared/api/baseApi'
import { fetchJSON } from '../../../shared/api/client'
import { useAuthenticatorStatusQuery } from '../mfa/api'
import { passkeyError, passkeyPath, usePasskeyAvailability, type Ceremony } from './browser'

type Passkey = { id: string; label: string; createdAt: string }

const { useListPasskeysQuery } = baseApi.injectEndpoints({
    endpoints: build => ({
        listPasskeys: build.query<Passkey[], void>({ query: () => '/auth/passkeys' }),
    }),
})

const notices = {
    disabled: 'Passkeys are not configured on this server.',
    'wrong-origin': 'Open the configured website to use passkeys.',
    unsupported: 'This browser does not support passkeys on this connection. Try a current browser over HTTPS.',
    error: 'Unable to check passkey availability. Reload the page to try again.',
}

export default function PasskeysPage() {
    const availability = usePasskeyAvailability()
    const list = useListPasskeysQuery(undefined, { skip: availability !== 'ready', refetchOnMountOrArgChange: true })
    const authenticator = useAuthenticatorStatusQuery(undefined, { skip: availability !== 'ready', refetchOnMountOrArgChange: true })
    const keys = list.data ?? []
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')
    const [notice, setNotice] = useState('')
    const [label, setLabel] = useState('')
    const [password, setPassword] = useState('')
    const [code, setCode] = useState('')

    async function add(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        setBusy(true)
        setError('')
        setNotice('')
        setPassword('')
        setCode('')
        try {
            const pending = await fetchJSON<Ceremony<PublicKeyCredentialCreationOptionsJSON>>(`${passkeyPath}/register/options`, {
                method: 'POST', body: JSON.stringify({ label, password, code }),
            })
            if (!pending) throw new Error('The server did not return a passkey challenge.')
            const publicKey = PublicKeyCredential.parseCreationOptionsFromJSON(pending.options)
            const credential = await navigator.credentials.create({ publicKey })
            if (!(credential instanceof PublicKeyCredential)) throw new Error('No passkey was created.')
            await fetchJSON(`${passkeyPath}/register/verify`, {
                method: 'POST', body: JSON.stringify({ id: pending.id, credential: credential.toJSON() }),
            })
            setLabel('')
            setNotice('Passkey added. You can use it the next time you sign in.')
            await list.refetch()
        } catch (err) {
            setError(passkeyError(err))
        } finally {
            setBusy(false)
        }
    }

    async function remove(key: Passkey) {
        if (!confirm(`Remove passkey “${key.label}” from this account?`)) return
        setBusy(true)
        setError('')
        setNotice('')
        try {
            await fetchJSON(`${passkeyPath}/${encodeURIComponent(key.id)}`, { method: 'DELETE' })
            setNotice('Passkey removed from this account.')
            await list.refetch()
        } catch (err) {
            setError(passkeyError(err))
        } finally {
            setBusy(false)
        }
    }

    return (
        <Stack spacing={2} sx={{ maxWidth: 720, mx: 'auto' }}>
            <Typography component="h1" variant="h4">Passkeys</Typography>
            <Typography>A passkey lets you sign in with your device PIN, fingerprint, or face recognition. Your password still works.</Typography>
            {availability === 'checking' && <LinearProgress aria-label="Checking passkey availability" />}
            {availability in notices && <Alert severity="warning">{notices[availability]}</Alert>}
            {error && <Alert severity="error">{error}</Alert>}
            {notice && <Alert severity="success">{notice}</Alert>}
            {availability === 'ready' && (
                <>
                    <Paper sx={{ p: 2 }}>
                        <Stack component="form" onSubmit={add} spacing={2}>
                            <Typography component="h2" variant="h6">Add a passkey</Typography>
                            <TextField label="Passkey name" value={label} onChange={event => setLabel(event.target.value)} required
                                slotProps={{ htmlInput: { maxLength: 80 } }} />
                            <TextField label="Confirm your password" type="password" autoComplete="current-password"
                                value={password} onChange={event => setPassword(event.target.value)} required />
                            {authenticator.data?.enabled !== false && (
                                <TextField label="Authenticator or recovery code" autoComplete="one-time-code"
                                    value={code} onChange={event => setCode(event.target.value)}
                                    required={authenticator.data?.enabled} slotProps={{ htmlInput: { maxLength: 64 } }} />
                            )}
                            <Button type="submit" variant="contained" disabled={busy || !label.trim() || !password} sx={{ alignSelf: 'start' }}>
                                Add passkey
                            </Button>
                        </Stack>
                    </Paper>
                    <Typography component="h2" variant="h6">Your passkeys</Typography>
                    {list.isLoading && <LinearProgress aria-label="Loading passkeys" />}
                    {list.isError && <Alert severity="error" action={<Button onClick={list.refetch}>Retry</Button>}>Could not load your passkeys.</Alert>}
                    {!list.isLoading && !list.isError && !keys.length && <Typography>No passkeys enrolled.</Typography>}
                    {keys.map(key => (
                        <Paper key={key.id} sx={{ p: 2 }}>
                            <Stack direction="row" spacing={2} sx={{ justifyContent: 'space-between', alignItems: 'center' }}>
                                <Stack>
                                    <Typography>{key.label}</Typography>
                                    <Typography variant="caption">Added {new Date(key.createdAt).toLocaleDateString()}</Typography>
                                </Stack>
                                <Button disabled={busy} color="error" onClick={() => void remove(key)} aria-label={`Remove ${key.label}`}>Remove</Button>
                            </Stack>
                        </Paper>
                    ))}
                </>
            )}
        </Stack>
    )
}
