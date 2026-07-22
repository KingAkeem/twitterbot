import * as React from 'react';
import {
  Avatar,
  ListItemAvatar
} from '@mui/material';
import { Check, NotInterested } from '@mui/icons-material';
import { useParams } from 'react-router-dom';
import { getUser } from './actions';
import { DetailList, EmptyState, ErrorState, LoadingState, ResultsList } from './QueryView';

const fields = ['username', 'id', 'name', 'description', 'location', 'url', 'verified'];

function verifiedIcon(field, user) {
  if (field !== 'verified') {
    return null;
  }

  return (
    <ListItemAvatar>
      <Avatar>{user[field] ? <Check /> : <NotInterested />}</Avatar>
    </ListItemAvatar>
  );
}

export default function UserProfile() {
	const username = useParams()["username"];

	const [user, setUser] = React.useState(null);
	const [error, setError] = React.useState('');
	const [loading, setLoading] = React.useState(false);
	React.useEffect(() => {
		setLoading(true);
		setError('');
		getUser(username)
			.then(data => setUser(data))
			.catch(err => setError(err.message))
			.finally(() => setLoading(false));
	}, [username]);

	if (loading) {
		return <LoadingState />;
	}
	if (error) {
		return <ErrorState error={error} />;
	}
	if (!user) {
		return <EmptyState>No profile found.</EmptyState>;
	}

	return (
		<ResultsList>
			<DetailList fields={fields} item={user} trailingIcon={verifiedIcon} />
		</ResultsList>
	)
}
