const API_BASE_URL = process.env.REACT_APP_API_BASE_URL || 'http://localhost:8081';

async function getJSON(path) {
  const response = await fetch(`${API_BASE_URL}${path}`);
  if (!response.ok) {
    let message = response.statusText;
    try {
      const body = await response.json();
      message = body.error || message;
    } catch (_) {
      // Keep the status text when the server response is not JSON.
    }
    throw new Error(message || `Request failed with status ${response.status}`);
  }

  return response.json();
}

export async function getServiceMeta() {
  return getJSON('/meta');
}

export async function getUser(username) {
  return getJSON(`/user/${encodeURIComponent(username)}`);
}

export async function getFollowers(username) {
  return getJSON(`/followers/${encodeURIComponent(username)}`);
}

export async function getFollowing(username) {
  return getJSON(`/following/${encodeURIComponent(username)}`);
}

export async function getTweets(username) {
  return getJSON(`/tweets/${encodeURIComponent(username)}`);
}
