import { useState, type FormEvent } from 'react'
import { Alert, Box, Button, LinearProgress, Paper, Stack, TextField, Typography } from '@mui/material'
import { fetchJSON } from '../../../shared/api/client'
import { mfaPath, useAuthenticatorStatusQuery } from './api'

type Setup = { secret: string; qr: string }

export default function AuthenticatorPage() {
    const status = useAuthenticatorStatusQuery(undefined, { refetchOnMountOrArgChange: true })
    const [setup, setSetup] = useState<Setup | null>(null)
    const [recoveryCodes, setRecoveryCodes] = useState<string[]>([])
    const [password, setPassword] = useState('')
    const [code, setCode] = useState('')
    const [busy, setBusy] = useState(false)
    const [error, setError] = useState('')
    const [notice, setNotice] = useState('')
    const active = status.data?.enabled

    async function submit(event: FormEvent<HTMLFormElement>) {
        event.preventDefault()
        setBusy(true)
        setError('')
        setNotice('')
        setPassword('')
        setCode('')
        try {
            if (active) {
                await fetchJSON(`${mfaPath}/disable`, { method: 'POST', body: JSON.stringify({ password, code }) })
                setRecoveryCodes([])
                setNotice('Authenticator MFA is disabled.')
                await status.refetch()
            } else if (setup) {
                const result = await fetchJSON<{ recoveryCodes: string[] }>(`${mfaPath}/confirm`, {
                    method: 'POST', body: JSON.stringify({ code }),
                })
                if (!result?.recoveryCodes.length) throw new Error('The server did not return recovery codes.')
                setRecoveryCodes(result.recoveryCodes)
                setSetup(null)
                setNotice('Authenticator MFA is enabled.')
                await status.refetch()
            } else {
                const result = await fetchJSON<Setup>(`${mfaPath}/setup`, {
                    method: 'POST', body: JSON.stringify({ password }),
                })
                if (!result?.qr || !result.secret) throw new Error('The server did not return an authenticator setup key.')
                setSetup(result)
            }
        } catch (err) {
            setError(err instanceof Error ? err.message : 'Unable to update authenticator settings.')
        } finally {
            setBusy(false)
        }
    }

    return (
        <Stack spacing={2} sx={{ maxWidth: 700, mx: 'auto' }}>
            <Typography component="h1" variant="h4">Authenticator MFA</Typography>
            <Typography>Use Google Authenticator or Microsoft Authenticator to add a code to password sign-in. Passkeys still sign in without a separate code.</Typography>
            {status.isLoading && <LinearProgress aria-label="Loading authenticator settings" />}
            {status.isError && <Alert severity="error" action={<Button onClick={status.refetch}>Retry</Button>}>Could not load authenticator settings.</Alert>}
            {status.data && !status.data.configured && <Alert severity="warning">Authenticator setup is not configured on this server.</Alert>}
            {error && <Alert severity="error">{error}</Alert>}
            {notice && <Alert severity="success">{notice}</Alert>}
            {recoveryCodes.length > 0 && (
                <Paper sx={{ p: 2 }}>
                    <Stack spacing={1.5}>
                        <Typography component="h2" variant="h6">Save your recovery codes now</Typography>
                        <Alert severity="warning">Each code works once. Store them somewhere safe; the app will not show them again.</Alert>
                        <TextField label="Recovery codes" value={recoveryCodes.join('\n')} multiline fullWidth
                            slotProps={{ input: { readOnly: true } }} />
                        <Button sx={{ alignSelf: 'start' }} onClick={() => setRecoveryCodes([])}>I saved my codes</Button>
                    </Stack>
                </Paper>
            )}
            {status.data && !status.isError && (active || status.data.configured) && (
                <Paper sx={{ p: 2 }}>
                    <Stack component="form" onSubmit={submit} spacing={2}>
                        <Typography component="h2" variant="h6">{active ? 'Disable authenticator MFA' : setup ? 'Confirm your authenticator' : 'Set up an authenticator'}</Typography>
                        {active && <Typography>{status.data.recoveryCodesRemaining} unused recovery codes remaining.</Typography>}
                        {setup && !active && (
                            <>
                                <Typography>In your authenticator, add an account and scan this QR code, then enter the six-digit code.</Typography>
                                <Box component="img" width={256} height={256} alt="Scan this QR code with your authenticator app"
                                    src={`data:image/png;base64,${setup.qr}`} sx={{ maxWidth: '100%', height: 'auto' }} />
                                <TextField label="Manual setup key" value={setup.secret} slotProps={{ input: { readOnly: true } }}
                                    helperText="If you cannot scan the QR code, enter this key as a time-based account." />
                            </>
                        )}
                        {(!setup || active) && <TextField label="Confirm your password" type="password" autoComplete="current-password"
                            value={password} onChange={event => setPassword(event.target.value)} required disabled={busy} />}
                        {(setup || active) && <TextField label={active ? 'Authenticator or recovery code' : 'Six-digit authenticator code'}
                            autoComplete="one-time-code" value={code} onChange={event => setCode(event.target.value)} required disabled={busy}
                            slotProps={{ htmlInput: active ? { maxLength: 64 } : { inputMode: 'numeric', pattern: '[0-9]{6}', maxLength: 6 } }} />}
                        <Stack direction="row" spacing={1}>
                            <Button variant="contained" type="submit" disabled={busy || status.isFetching} color={active ? 'error' : 'primary'}>
                                {active ? 'Disable MFA' : setup ? 'Enable MFA' : 'Show setup QR code'}
                            </Button>
                            {setup && !active && <Button disabled={busy} onClick={() => { setSetup(null); setCode(''); setError('') }}>Start over</Button>}
                        </Stack>
                    </Stack>
                </Paper>
            )}
        </Stack>
    )
}
