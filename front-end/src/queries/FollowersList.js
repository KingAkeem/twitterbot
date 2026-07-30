import * as React from 'react';

import {
	Divider,
} from '@mui/material';

import { useParams } from 'react-router-dom';
import { getFollowers } from './actions';
import { DetailList, EmptyState, ErrorState, LoadingState, ResultsList } from './QueryView';

const fields = ['username', 'id', 'name', 'description', 'location', 'url'];

export default function FollowList() {
	const username = useParams()["username"];

	const [followList, setFollowList] = React.useState([]);
	const [error, setError] = React.useState('');
	const [loading, setLoading] = React.useState(false);
	React.useEffect(() => {
		setLoading(true);
		setError('');
		getFollowers(username)
			.then(data => setFollowList(data || []))
			.catch(err => setError(err.message))
			.finally(() => setLoading(false));
	}, [username]);

	if (loading) {
		return <LoadingState />;
	}
	if (error) {
		return <ErrorState error={error} />;
	}
	if (!followList.length) {
		return <EmptyState>No followers found.</EmptyState>;
	}

	return (
		<ResultsList>
			{followList.map(user => {
				return (
					<React.Fragment key={user.id}>
						<DetailList fields={fields} item={user} />
						<Divider />
					</React.Fragment>
				);
			})}
		</ResultsList>
	)
}
