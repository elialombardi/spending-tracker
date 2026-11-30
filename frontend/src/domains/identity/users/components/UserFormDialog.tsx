import React from 'react';
import {
  Dialog,
  DialogTitle,
  DialogContent,
  DialogActions,
  Box,
  TextField,
  FormControl,
  FormControlLabel,
  InputLabel,
  Select,
  Switch,
  MenuItem,
  Button,
} from '@mui/material';

const UserFormDialog = ({
  open,
  onClose,
  onSubmit,
  formData,
  onFormChange,
  onDisabledChange,
  editingSelf,
  isEditing,
  loading,
}) => {
  const isFormValid = formData.username.trim().length >= 3 &&
    ((isEditing && !formData.password) || formData.password.length >= 6);

  return (
    <Dialog open={open} onClose={onClose} maxWidth="sm" fullWidth>
      <DialogTitle>
        {isEditing ? 'Edit User' : 'Create New User'}
      </DialogTitle>
      <DialogContent>
        <Box sx={{ pt: 2, display: 'flex', flexDirection: 'column', gap: 2 }}>
          <TextField
            name="username"
            label="Username"
            value={formData.username}
            onChange={onFormChange}
            fullWidth
            required
            autoFocus
          />
          {!isEditing && (
            <TextField
              name="password"
              label="Password"
              type="password"
              value={formData.password}
              onChange={onFormChange}
              fullWidth
              required
              helperText="Minimum 6 characters"
            />
          )}
          {isEditing && (
            <TextField
              name="password"
              label="New Password"
              type="password"
              value={formData.password}
              onChange={onFormChange}
              fullWidth
              helperText="Leave blank to keep current password"
            />
          )}
          <FormControl fullWidth>
            <InputLabel id="manage-user-role">Role</InputLabel>
            <Select
              name="role"
              value={formData.role}
              onChange={onFormChange}
              label="Role"
              labelId="manage-user-role"
              disabled={editingSelf}
            >
              <MenuItem value="Admin">Admin</MenuItem>
              <MenuItem value="Writer">Writer</MenuItem>
              <MenuItem value="Reader">Reader</MenuItem>
            </Select>
          </FormControl>
          {isEditing && (
            <FormControlLabel
              label="Disable account"
              control={<Switch checked={formData.disabled} disabled={editingSelf}
                onChange={(_, checked) => onDisabledChange(checked)} />}
            />
          )}
        </Box>
      </DialogContent>
      <DialogActions>
        <Button onClick={onClose}>Cancel</Button>
        <Button
          onClick={onSubmit}
          variant="contained"
          disabled={!isFormValid || loading}
        >
          {loading ? 'Saving...' : isEditing ? 'Update' : 'Create'}
        </Button>
      </DialogActions>
    </Dialog>
  );
};

export default React.memo(UserFormDialog);