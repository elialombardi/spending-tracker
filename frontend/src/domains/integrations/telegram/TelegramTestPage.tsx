import { Alert, Button, LinearProgress, Paper, Stack, Typography } from '@mui/material';
import { baseApi } from '../../../shared/api/baseApi';

const api = baseApi.injectEndpoints({
    endpoints: build => ({
        telegramConfiguration: build.query<{ configured: boolean }, void>({ query: () => '/telegram/configuration' }),
        sendTelegramTest: build.mutation<void, void>({ query: () => ({ url: '/telegram/test', method: 'POST' }) }),
    }),
});

export default function TelegramTestPage() {
    const config = api.useTelegramConfigurationQuery(undefined, { refetchOnMountOrArgChange: true });
    const [sendTest, test] = api.useSendTelegramTestMutation();
    const testError = test.error && 'data' in test.error ? test.error.data : undefined;
    const message = testError && typeof testError === 'object' && 'error' in testError && typeof testError.error === 'string'
        ? testError.error : 'Could not confirm the test notification. Check the configured chat before retrying.';

    return (
        <Stack spacing={2} sx={{ maxWidth: 720, mx: 'auto' }}>
            <Typography variant="h4" component="h1">Telegram notification test</Typography>
            <Paper sx={{ p: 2 }}>
                <Stack spacing={2}>
                    <Typography>Send a test message to the Telegram chat configured on this server. This does not change any notification settings.</Typography>
                    {config.isLoading && <LinearProgress aria-label="Checking Telegram configuration" />}
                    {config.isError && (
                        <Alert severity="error" action={<Button onClick={config.refetch} disabled={config.isFetching}>Retry</Button>}>
                            Could not check the Telegram configuration.
                        </Alert>
                    )}
                    {config.data?.configured === false && (
                        <Alert severity="warning">Set TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID on the server to enable notifications.</Alert>
                    )}
                    {test.isSuccess && <Alert severity="success">Telegram accepted the test notification. Check the configured chat.</Alert>}
                    {test.isError && <Alert severity="error">{message}</Alert>}
                    <Button variant="contained" sx={{ alignSelf: 'start' }}
                        disabled={!config.data?.configured || config.isError || config.isFetching || test.isLoading}
                        onClick={() => void sendTest()}>
                        {test.isLoading ? 'Sending test notification…' : 'Send test notification'}
                    </Button>
                </Stack>
            </Paper>
        </Stack>
    );
}
