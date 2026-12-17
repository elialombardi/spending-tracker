import Box from '@mui/material/Box';
import Button from '@mui/material/Button';
import Popover from '@mui/material/Popover';
import ListItemButton from '@mui/material/ListItemButton';
import MenuItem from '@mui/material/MenuItem';
import Select from '@mui/material/Select';
import FormControl from '@mui/material/FormControl';
import Divider from '@mui/material/Divider';
import Typography from '@mui/material/Typography';
import Avatar from '@mui/material/Avatar';
import { useState } from 'react';
import type { AuthSession } from '../../domains/identity/types';
import { useNavigate } from 'react-router-dom';

// Define theme options if needed
const THEMES = ['light', 'dark', 'solarized', 'auto'] as const;

interface UserMenuProps {
  session: AuthSession | null;
  onLogout: () => void;
  isAdminUser: boolean;
  themeName: string;
  setThemeName: (theme: string) => void;
}

function UserMenu({
  session,
  onLogout,
  isAdminUser,
  themeName,
  setThemeName
}: UserMenuProps) {
  const [anchorEl, setAnchorEl] = useState<null | HTMLElement>(null);
  const open = Boolean(anchorEl);
  const navigate = useNavigate();

  const handleClick = (event: React.MouseEvent<HTMLButtonElement>) => {
    setAnchorEl(event.currentTarget);
  };

  const handleClose = () => {
    setAnchorEl(null);
  };

  const handleNavigateToUsers = () => {
    navigate('/users');
    handleClose();
  };

  // Get user initials for avatar
  const getInitials = () => {
    if (!session?.username) return 'U';
    return session.username
      .split(' ')
      .map(word => word[0])
      .join('')
      .toUpperCase()
      .slice(0, 2);
  };

  // Get display name - handle cases where name might have spaces or be "Picci's User"
  const getDisplayName = () => {
    if (!session?.username) return 'User';
    return session.username;
  };

  // Get role display - if session has role property, use it
  const getRoleDisplay = () => {
    if (session?.role) return session.role;
    return 'User';
  };

  return (
    <Box sx={{ flexShrink: 0 }}>
      <Button
        aria-label="Account menu"
        aria-expanded={open}
        aria-haspopup="dialog"
        onClick={handleClick}
        variant="outlined"
        fullWidth
        sx={{
          textTransform: 'none',
          fontWeight: 500,
          borderRadius: 2,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'flex-start',
          gap: 1.5,
          minHeight: 52,
          px: 1.5,
          borderColor: 'divider',
          color: 'text.primary',
          whiteSpace: 'nowrap',
        }}
      >
        <Avatar
          sx={{
            width: 32,
            height: 32,
            fontSize: '0.8rem',
            bgcolor: 'primary.main',
            color: 'primary.contrastText',
            flexShrink: 0,
          }}
        >
          {getInitials()}
        </Avatar>
        <Box sx={{
          display: 'flex',
          flexDirection: 'column',
          alignItems: 'flex-start',
          lineHeight: 1.2,
          minWidth: 0,
        }}>
          <Typography variant="body2" noWrap sx={{ fontWeight: 600, maxWidth: '100%' }}>
            {getDisplayName()}
          </Typography>
          <Typography variant="caption" color="text.secondary" noWrap sx={{ maxWidth: '100%' }}>
            {getRoleDisplay()}
          </Typography>
        </Box>
      </Button>

      <Popover
        anchorEl={anchorEl}
        open={open}
        onClose={handleClose}
        anchorOrigin={{
          vertical: 'top',
          horizontal: 'left',
        }}
        transformOrigin={{
          vertical: 'bottom',
          horizontal: 'left',
        }}
        slotProps={{
          paper: {
            role: 'dialog',
            'aria-label': 'Account settings',
            sx: {
              minWidth: 260,
              maxWidth: 320,
              py: 1,
              mb: 1,
              borderRadius: 2,
              boxShadow: '0 4px 20px rgba(0,0,0,0.15)',
              overflow: 'visible',
            }
          }
        }}
      >
        {/* User info header with avatar */}
        <Box sx={{
          px: 2,
          py: 1.5,
          display: 'flex',
          alignItems: 'center',
          gap: 2,
        }}>
          <Avatar
            sx={{
              width: 48,
              height: 48,
              bgcolor: 'primary.main',
              fontSize: '1.2rem',
              fontWeight: 600,
              flexShrink: 0,
            }}
          >
            {getInitials()}
          </Avatar>
          <Box sx={{ flex: 1, minWidth: 0 }}>
            <Typography variant="subtitle1" sx={{
              fontWeight: 600,
              lineHeight: 1.2,
              wordBreak: 'break-word',
            }}>
              {getDisplayName()}
            </Typography>
            {session?.role && (
              <Typography variant="body2" color="text.secondary" sx={{ lineHeight: 1.2 }}>
                {session.role}
              </Typography>
            )}

          </Box>
        </Box>

        <Divider sx={{ my: 0.5 }} />

        {/* Theme selector */}
        <Box sx={{ px: 2, py: 1 }}>
          <Typography variant="caption" color="text.secondary" sx={{ display: 'block', mb: 0.5 }}>
            Theme
          </Typography>
          <FormControl fullWidth size="small">
            <Select
              inputProps={{ 'aria-label': 'Theme' }}
              value={themeName}
              onChange={(event) => setThemeName(event.target.value)}
              onClick={(e) => e.stopPropagation()}
              size="small"
              sx={{
                '& .MuiSelect-select': {
                  py: 0.75,
                  fontSize: '0.875rem',
                }
              }}
            >
              {THEMES.map((theme) => (
                <MenuItem key={theme} value={theme}>
                  {theme.charAt(0).toUpperCase() + theme.slice(1)}
                </MenuItem>
              ))}
            </Select>
          </FormControl>
        </Box>

        <Divider sx={{ my: 0.5 }} />

        <ListItemButton onClick={() => { navigate('/devices'); handleClose(); }} sx={{ py: 1 }}>
          Registered devices
        </ListItemButton>
        <ListItemButton onClick={() => { navigate('/passkeys'); handleClose(); }} sx={{ py: 1 }}>
          Passkeys
        </ListItemButton>
        <ListItemButton onClick={() => { navigate('/authenticator'); handleClose(); }} sx={{ py: 1 }}>
          Authenticator MFA
        </ListItemButton>

        {/* Admin users button */}
        {isAdminUser && (
          <>
            <ListItemButton onClick={handleNavigateToUsers} sx={{ py: 1 }}>
              Manage Users
            </ListItemButton>
            <Divider sx={{ my: 0.5 }} />
          </>
        )}

        <ListItemButton onClick={onLogout} sx={{
          color: 'error.main',
          py: 1,
          '&:hover': {
            backgroundColor: 'error.light',
            color: 'error.dark',
          }
        }}>
          Logout
        </ListItemButton>
      </Popover>
    </Box>
  );
}

export default UserMenu;