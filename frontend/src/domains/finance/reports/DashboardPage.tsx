import Box from '@mui/material/Box';
import DashboardRoot from './DashboardRoot';

function DashboardPage() {
    return (
        <Box
            sx={{
                display: 'flex',
                flexDirection: 'column',
                gap: 2,
                width: '100%',
                minHeight: 'calc(100vh - 96px)',
                px: { xs: 1, sm: 1.5 },
                py: { xs: 1, sm: 1.5 },
                boxSizing: 'border-box',
            }}
        >
            <DashboardRoot />
        </Box>
    );
}

export default DashboardPage;