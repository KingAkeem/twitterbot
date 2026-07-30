export const serviceMeta = {
  mode: 'demo',
  demo_username: 'demo_analyst',
};

export const profile = {
  name: 'Demo Analyst',
  username: 'demo_analyst',
  id: 'demo-user-001',
  description: 'Fixture-backed OSINT researcher account for local demonstrations.',
  location: 'New York, NY',
  profile_image_url: '',
  url: 'https://example.com/demo-analyst',
  verified: false,
};

export const posts = [
  {
    id: 'demo-post-001',
    text: 'Published a methodology note on preserving source provenance in public-data research.',
    lang: 'en',
    source: 'Demo fixture',
  },
];

export const followers = [
  {
    name: 'Jordan Rivera',
    username: 'jr_publicdata',
    id: 'demo-follower-001',
    description: 'Open-data researcher.',
    location: 'Chicago, IL',
    url: 'https://example.com/jr-publicdata',
  },
];

export const following = [
  {
    name: 'Public Records Lab',
    username: 'public_records_lab',
    id: 'demo-following-001',
    description: 'Tools and methods for responsible public-record research.',
    location: 'Washington, DC',
    url: 'https://example.com/public-records-lab',
  },
];
