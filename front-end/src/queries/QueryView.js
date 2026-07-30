import * as React from 'react';
import {
  Alert,
  Avatar,
  Box,
  CircularProgress,
  Divider,
  List,
  ListItem,
  ListItemAvatar,
  ListItemText,
  Typography
} from '@mui/material';

export function LoadingState() {
  return (
    <Box data-testid="query-loading" sx={{ display: 'flex', justifyContent: 'center', p: 4 }}>
      <CircularProgress aria-label="Loading" />
    </Box>
  );
}

export function EmptyState({ children }) {
  return (
    <Typography data-testid="query-empty" color="text.secondary" sx={{ p: 3 }}>
      {children}
    </Typography>
  );
}

export function ErrorState({ error }) {
  return (
    <Alert data-testid="query-error" severity="error" sx={{ maxWidth: 700 }}>
      {error}
    </Alert>
  );
}

export function DetailList({ fields, item, avatarField = 'username', trailingIcon }) {
  return (
    <>
      {fields.map((field, index) => (
        <React.Fragment key={field}>
          <ListItem data-testid={`detail-field-${field}`} alignItems="flex-start">
            {field === avatarField && item.profile_image_url ? (
              <ListItemAvatar>
                <Avatar alt={String(item[field] || '')} src={item.profile_image_url} />
              </ListItemAvatar>
            ) : null}
            <ListItemText
              primary={field.toUpperCase()}
              primaryTypographyProps={{ color: 'primary' }}
              secondary={formatValue(item[field])}
            />
            {trailingIcon && trailingIcon(field, item)}
          </ListItem>
          {index !== fields.length - 1 ? (
            <Divider variant={field === avatarField ? 'inset' : 'fullWidth'} component="li" />
          ) : null}
        </React.Fragment>
      ))}
    </>
  );
}

export function ResultsList({ children }) {
  return (
    <List data-testid="query-results" sx={{ width: '100%', maxWidth: 720, bgcolor: 'background.paper' }}>
      {children}
    </List>
  );
}

function formatValue(value) {
  if (value === true) {
    return 'Yes';
  }
  if (value === false) {
    return 'No';
  }
  if (value === null || value === undefined || value === '') {
    return 'Not provided';
  }
  return String(value);
}
