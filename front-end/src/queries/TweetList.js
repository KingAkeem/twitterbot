import * as React from 'react';

import {
	Divider,
} from '@mui/material';

import { useParams } from 'react-router-dom';
import { getTweets } from './actions';
import { DetailList, EmptyState, ErrorState, LoadingState, ResultsList } from './QueryView';

const fields = ['id', 'text', 'lang', 'source'];

export default function TweetList() {
	const username = useParams()["username"];

	const [tweetList, setTweetList] = React.useState([]);
	const [error, setError] = React.useState('');
	const [loading, setLoading] = React.useState(false);
	React.useEffect(() => {
		setLoading(true);
		setError('');
		getTweets(username)
			.then(data => setTweetList(data || []))
			.catch(err => setError(err.message))
			.finally(() => setLoading(false));
	}, [username]);

	if (loading) {
		return <LoadingState />;
	}
	if (error) {
		return <ErrorState error={error} />;
	}
	if (!tweetList.length) {
		return <EmptyState>No tweets found.</EmptyState>;
	}

	return (
		<ResultsList>
			{tweetList && tweetList.map(tweet => {
				return (
					<React.Fragment key={tweet.id}>
						<DetailList fields={fields} item={tweet} avatarField="" />
						<Divider />
					</React.Fragment>
				);
			})}
		</ResultsList>
	)
}
