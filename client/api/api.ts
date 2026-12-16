interface getItemsArgs {
  limit: number;
  period: string;
  page: number;
  artist_id?: number;
  album_id?: number;
  track_id?: number;
}
interface getActivityArgs {
  step: string;
  range: number;
  month: number;
  year: number;
  artist_id: number;
  album_id: number;
  track_id: number;
}
interface timeframe {
  week?: number;
  month?: number;
  year?: number;
  from?: number;
  to?: number;
  period?: string;
}
interface getInterestArgs {
  buckets: number;
  artist_id: number;
  album_id: number;
  track_id: number;
}

async function handleJson<T>(r: Response): Promise<T> {
  if (!r.ok) {
    const err = await r.json();
    throw Error(err.error);
  }
  return (await r.json()) as T;
}

export async function apiFetch<T>(
  path: string,
  params?: Record<string, string | number | undefined>,
): Promise<T> {
  let url = path;
  if (params) {
    const searchParams = new URLSearchParams();
    for (const [key, val] of Object.entries(params)) {
      if (val !== undefined) searchParams.set(key, String(val));
    }
    const qs = searchParams.toString();
    if (qs) url += "?" + qs;
  }
  const r = await fetch(url);
  return handleJson<T>(r);
}

async function getTopAlbums(
  args: getItemsArgs,
): Promise<PaginatedResponse<Ranked<Album>>> {
  let url = `/apis/web/v1/top/albums?period=${args.period}&limit=${args.limit}&page=${args.page}`;
  if (args.artist_id) url += `&artist_id=${args.artist_id}`;

  const r = await fetch(url);
  return handleJson<PaginatedResponse<Ranked<Album>>>(r);
}

function search(q: string): Promise<SearchResponse> {
  q = encodeURIComponent(q);
  return fetch(`/apis/web/v1/search?q=${q}`).then(
    (r) => r.json() as Promise<SearchResponse>,
  );
}

function imageUrl(id: string, size: string) {
  if (!id) {
    id = "default";
  }
  return `/image/${size}/${id}`;
}
function replaceImage(
  type: string,
  id: string,
  form: FormData,
): Promise<Response> {
  return fetch(`/apis/web/v1/${type}/${id}/image`, {
    method: "PATCH",
    body: form,
  });
}

function mergeTracks(from: number, to: number): Promise<Response> {
  return fetch(`/apis/web/v1/track/${to}/merge`, {
    method: "POST",
    body: JSON.stringify({ merge_from_id: from }),
  });
}
function mergeAlbums(
  from: number,
  to: number,
  replaceImage: boolean,
): Promise<Response> {
  return fetch(`/apis/web/v1/album/${to}/merge`, {
    method: "POST",
    body: JSON.stringify({ merge_from_id: from, replace_image: replaceImage }),
  });
}
function mergeArtists(
  from: number,
  to: number,
  replaceImage: boolean,
): Promise<Response> {
  return fetch(`/apis/web/v1/artist/${to}/merge`, {
    method: "POST",
    body: JSON.stringify({ merge_from_id: from, replace_image: replaceImage }),
  });
}
function login(
  username: string,
  password: string,
  remember: boolean,
): Promise<Response> {
  return fetch(`/apis/web/v1/login`, {
    method: "POST",
    body: JSON.stringify({
      username: username,
      password: password,
      remember_me: remember,
    }),
    headers: {
      "Content-Type": "application/json",
    },
  });
}
function register(
  username: string,
  password: string,
  displayName: string,
  remember: boolean,
): Promise<Response> {
  return fetch(`/apis/web/v1/register`, {
    method: "POST",
    body: JSON.stringify({
      username: username,
      password: password,
      display_name: displayName,
      remember_me: remember,
    }),
    headers: {
      "Content-Type": "application/json",
    },
  });
}
function logout(): Promise<Response> {
  return fetch(`/apis/web/v1/logout`, {
    method: "POST",
  });
}

function getCfg(): Promise<Config> {
  return fetch(`/apis/web/v1/config`).then((r) => r.json() as Promise<Config>);
}

function submitListen(id: string, ts: Date): Promise<Response> {
  const ms = new Date(ts).getTime();
  const unix = Math.floor(ms / 1000);
  return fetch(`/apis/web/v1/listens`, {
    method: "POST",
    body: JSON.stringify({
      track_id: Number(id),
      unix: unix,
      client: "Koito Web UI",
    }),
    headers: {
      "Content-Type": "application/json",
    },
  });
}

function getApiKeys(): Promise<ApiKey[]> {
  return fetch(`/apis/web/v1/user/apikeys`).then(
    (r) => r.json() as Promise<ApiKey[]>,
  );
}
const createApiKey = async (label: string): Promise<ApiKey> => {
  const r = await fetch(`/apis/web/v1/user/apikeys`, {
    method: "POST",
    body: JSON.stringify({ label: label }),
    headers: {
      "Content-Type": "application/json",
    },
  });
  if (!r.ok) {
    let errorMessage = `error: ${r.status}`;
    try {
      const errorData: ApiError = await r.json();
      if (errorData && typeof errorData.error === "string") {
        errorMessage = errorData.error;
      }
    } catch (e) {
      console.error("unexpected api error:", e);
    }
    throw new Error(errorMessage);
  }
  const data: ApiKey = await r.json();
  return data;
};
function deleteApiKey(id: number): Promise<Response> {
  return fetch(`/apis/web/v1/user/apikeys/${id}`, {
    method: "DELETE",
  });
}
function updateApiKeyLabel(id: number, label: string): Promise<Response> {
  return fetch(`/apis/web/v1/user/apikeys/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ label: label }),
    headers: {
      "Content-Type": "application/json",
    },
  });
}

function deleteItem(itemType: string, id: number): Promise<Response> {
  return fetch(`/apis/web/v1/${itemType}/${id}`, {
    method: "DELETE",
  });
}
function updateUser(username: string, password: string) {
  const form = new URLSearchParams();
  form.append("username", username);
  form.append("password", password);
  return fetch(`/apis/web/v1/user`, {
    method: "PATCH",
    body: JSON.stringify({ username: username, password: password }),
    headers: {
      "Content-Type": "application/json",
    },
  });
}
function getAliases(type: string, id: number): Promise<Alias[]> {
  return fetch(`/apis/web/v1/${type}/${id}/aliases`).then(
    (r) => r.json() as Promise<Alias[]>,
  );
}
function createAlias(
  type: string,
  id: number,
  alias: string,
): Promise<Response> {
  return fetch(`/apis/web/v1/${type}/${id}/aliases`, {
    method: "POST",
    body: JSON.stringify({ alias: alias }),
  });
}
function deleteAlias(
  type: string,
  id: number,
  alias: string,
): Promise<Response> {
  return fetch(`/apis/web/v1/${type}/${id}/aliases`, {
    method: "DELETE",
    body: JSON.stringify({ alias: alias }),
  });
}
function setPrimaryAlias(
  type: string,
  id: number,
  alias: string,
): Promise<Response> {
  return fetch(`/apis/web/v1/${type}/${id}/aliases/primary`, {
    method: "PATCH",
    body: JSON.stringify({ alias: alias }),
  });
}
function updateMbzId(
  type: string,
  id: number,
  mbzid: string,
): Promise<Response> {
  return fetch(`/apis/web/v1/${type}/${id}`, {
    method: "PATCH",
    body: JSON.stringify({ mbid: mbzid }),
  });
}
function getAlbum(id: number): Promise<Album> {
  return fetch(`/apis/web/v1/album/${id}`).then(
    (r) => r.json() as Promise<Album>,
  );
}

function deleteListen(listen: Listen): Promise<Response> {
  const ms = new Date(listen.time).getTime();
  const unix = Math.floor(ms / 1000);
  return fetch(
    `/apis/web/v1/listens?track_id=${listen.track.id}&unix=${unix}`,
    {
      method: "DELETE",
    },
  );
}
function getExport() {}

async function getRewindStats(args: timeframe): Promise<RewindStats> {
  const r = await fetch(
    `/apis/web/v1/summary?week=${args.week}&month=${args.month}&year=${args.year}&from=${args.from}&to=${args.to}`,
  );
  return handleJson<RewindStats>(r);
}

async function getAccount(username?: string): Promise<User> {
  return apiFetch<User>(
    `/apis/web/v1/account`,
    username ? { user: username } : undefined,
  );
}

async function listUsers(): Promise<User[]> {
  return apiFetch<User[]>(`/apis/web/v1/users`);
}

function updateUserProfile(opts: {
  username?: string;
  password?: string;
  display_name?: string;
  bio?: string;
  banner_pos_x?: number;
  banner_pos_y?: number;
  banner_zoom?: number;
}): Promise<Response> {
  return fetch(`/apis/web/v1/user`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(opts),
  });
}

function uploadAvatar(form: FormData): Promise<Response> {
  return fetch(`/apis/web/v1/user/avatar`, {
    method: "PATCH",
    body: form,
  });
}

function deleteAvatar(): Promise<Response> {
  return fetch(`/apis/web/v1/user/avatar`, {
    method: "DELETE",
  });
}

function uploadBanner(form: FormData): Promise<Response> {
  return fetch(`/apis/web/v1/user/banner`, {
    method: "PATCH",
    body: form,
  });
}

function deleteBanner(): Promise<Response> {
  return fetch(`/apis/web/v1/user/banner`, {
    method: "DELETE",
  });
}

async function getObsessions(username?: string): Promise<ObsessionsResponse> {
  return apiFetch<ObsessionsResponse>(
    `/apis/web/v1/obsessions`,
    username ? { user: username } : undefined,
  );
}

function setObsession(trackId: number, reason: string): Promise<Response> {
  return fetch(`/apis/web/v1/obsessions`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ track_id: trackId, reason }),
  });
}

function clearCurrentObsession(): Promise<Response> {
  return fetch(`/apis/web/v1/obsessions/current`, {
    method: "DELETE",
  });
}

function deleteObsession(id: number): Promise<Response> {
  return fetch(`/apis/web/v1/obsessions/${id}`, {
    method: "DELETE",
  });
}

function importObsessions(items: ImportObsessionItem[]): Promise<Response> {
  return fetch(`/apis/web/v1/obsessions/import`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ items }),
  });
}

async function getPlaylists(username?: string): Promise<Playlist[]> {
  return apiFetch<Playlist[]>(
    `/apis/web/v1/playlists`,
    username ? { user: username } : undefined,
  );
}

async function getPlaylist(id: number): Promise<Playlist> {
  return apiFetch<Playlist>(`/apis/web/v1/playlists/${id}`);
}

async function createPlaylist(data: {
  title: string;
  description?: string;
  is_public?: boolean;
}): Promise<Playlist> {
  const r = await fetch(`/apis/web/v1/playlists`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return handleJson<Playlist>(r);
}

async function updatePlaylist(
  id: number,
  data: { title?: string; description?: string; is_public?: boolean },
): Promise<Playlist> {
  const r = await fetch(`/apis/web/v1/playlists/${id}`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify(data),
  });
  return handleJson<Playlist>(r);
}

function deletePlaylist(id: number): Promise<Response> {
  return fetch(`/apis/web/v1/playlists/${id}`, { method: "DELETE" });
}

function uploadPlaylistImage(id: number, data: FormData): Promise<Response> {
  return fetch(`/apis/web/v1/playlists/${id}/image`, {
    method: "PATCH",
    body: data,
  });
}

function deletePlaylistImage(id: number): Promise<Response> {
  return fetch(`/apis/web/v1/playlists/${id}/image`, { method: "DELETE" });
}

function addTrackToPlaylist(id: number, trackId: number): Promise<Response> {
  return fetch(`/apis/web/v1/playlists/${id}/tracks`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ track_id: trackId }),
  });
}

function removeTrackFromPlaylist(id: number, itemId: number): Promise<Response> {
  return fetch(`/apis/web/v1/playlists/${id}/tracks/${itemId}`, {
    method: "DELETE",
  });
}

async function reorderPlaylistTracks(
  id: number,
  itemIds: number[],
): Promise<Playlist> {
  const r = await fetch(`/apis/web/v1/playlists/${id}/reorder`, {
    method: "PATCH",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ item_ids: itemIds }),
  });
  return handleJson<Playlist>(r);
}

function playlistJspfUrl(id: number): string {
  return `/apis/web/v1/playlists/${id}/jspf`;
}

function authorizeLfmToken(token: string): Promise<Response> {
  return fetch(`/apis/web/v1/auth/lastfm/authorize`, {
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ token }),
  });
}

async function getOIDCIdentities(): Promise<OIDCIdentity[]> {
  return apiFetch<OIDCIdentity[]>(`/apis/web/v1/user/oidc`);
}

function unlinkOIDCIdentity(id: number): Promise<Response> {
  return fetch(`/apis/web/v1/user/oidc/${id}`, { method: "DELETE" });
}

export {
  getTopAlbums,
  search,
  replaceImage,
  mergeTracks,
  mergeAlbums,
  mergeArtists,
  imageUrl,
  login,
  register,
  logout,
  getCfg,
  getAccount,
  listUsers,
  deleteItem,
  updateUser,
  updateUserProfile,
  uploadAvatar,
  deleteAvatar,
  uploadBanner,
  deleteBanner,
  getObsessions,
  setObsession,
  clearCurrentObsession,
  deleteObsession,
  importObsessions,
  getPlaylists,
  getPlaylist,
  createPlaylist,
  updatePlaylist,
  deletePlaylist,
  uploadPlaylistImage,
  deletePlaylistImage,
  addTrackToPlaylist,
  removeTrackFromPlaylist,
  reorderPlaylistTracks,
  playlistJspfUrl,
  authorizeLfmToken,
  getOIDCIdentities,
  unlinkOIDCIdentity,
  getAliases,
  createAlias,
  deleteAlias,
  setPrimaryAlias,
  updateMbzId,
  getApiKeys,
  createApiKey,
  deleteApiKey,
  updateApiKeyLabel,
  deleteListen,
  getAlbum,
  getExport,
  submitListen,
  getRewindStats,
};
type ImageList = {
  xs: string;
  small: string;
  medium: string;
  large: string;
  xl: string;
};
type Track = {
  id: number;
  title: string;
  artists: SimpleArtists[];
  listen_count: number;
  image: ImageList;
  album_id: number;
  musicbrainz_id: string;
  time_listened: number;
  first_listen: number;
  all_time_rank: number;
};
type SimpleTrack = {
  id: number;
  title: string;
  artists: SimpleArtists[];
  image: ImageList;
};
type Artist = {
  id: number;
  name: string;
  image: ImageList;
  aliases: string[];
  listen_count: number;
  musicbrainz_id: string;
  time_listened: number;
  first_listen: number;
  is_primary: boolean;
  all_time_rank: number;
};
type Album = {
  id: number;
  title: string;
  image: ImageList;
  listen_count: number;
  is_various_artists: boolean;
  artists: SimpleArtists[];
  musicbrainz_id: string;
  time_listened: number;
  first_listen: number;
  all_time_rank: number;
};
type Alias = {
  id: number;
  alias: string;
  source: string;
  is_primary: boolean;
};
type Listen = {
  time: string;
  track: SimpleTrack;
};
type PaginatedResponse<T> = {
  items: T[];
  total_record_count: number;
  has_next_page: boolean;
  current_page: number;
  items_per_page: number;
};
type Ranked<T> = {
  item: T;
  rank: number;
};
type ListenActivityItem = {
  start_time: Date;
  listens: number;
};
type ListenActivityResponse = {
  activity: ListenActivityItem[];
  streak: number;
};
type InterestBucket = {
  bucket_start: Date;
  bucket_end: Date;
  listen_count: number;
};
type SimpleArtists = {
  name: string;
  id: number;
};
type Stats = {
  listen_count: number;
  track_count: number;
  album_count: number;
  artist_count: number;
  minutes_listened: number;
  days_active: number;
  avg_daily_plays: number;
  tracks_per_artist: number;
  albums_per_artist: number;
  longest_streak: number;
};
type SearchResponse = {
  albums: Album[];
  artists: Artist[];
  tracks: Track[];
};
type User = {
  id: number;
  username: string;
  display_name: string;
  bio: string;
  avatar: ImageList;
  banner: string;
  banner_pos_x: number;
  banner_pos_y: number;
  banner_zoom: number;
  role: "user" | "admin";
};
type ApiKey = {
  id: number;
  key: string;
  label: string;
  created_at: Date;
};
type ApiError = {
  error: string;
};
type Config = {
  default_theme: string;
  oidc_enabled?: boolean;
  oidc_provider_name?: string;
};
type OIDCIdentity = {
  id: number;
  user_id: number;
  issuer: string;
  subject: string;
  email: string;
  created_at: string;
};
type Obsession = {
  id: number;
  user_id: number;
  track: SimpleTrack;
  reason: string;
  created_at: string;
  expires_at: string;
  is_active: boolean;
};
type ObsessionsResponse = {
  current: Obsession | null;
  items: Obsession[];
  total_count: number;
};
type ImportObsessionItem = {
  artist: string;
  track: string;
  album?: string;
  reason?: string;
  created_at?: number;
  expires_at?: number;
};
type PlaylistTrack = {
  id: number;
  position: number;
  added_at: string;
  album_id?: number;
  album_title?: string;
  duration: number;
  track: SimpleTrack;
};
type Playlist = {
  id: number;
  user_id: number;
  username?: string;
  title: string;
  description: string;
  image?: ImageList;
  is_public: boolean;
  track_count: number;
  total_duration: number;
  created_at: string;
  updated_at: string;
  tracks?: PlaylistTrack[];
};
type NowPlaying = {
  currently_playing: boolean;
  track: Track;
};
type RewindStats = {
  title: string;
  top_artists: Ranked<Artist>[];
  top_albums: Ranked<Album>[];
  top_tracks: Ranked<Track>[];
  minutes_listened: number;
  avg_minutes_listened_per_day: number;
  plays: number;
  avg_plays_per_day: number;
  unique_tracks: number;
  unique_albums: number;
  unique_artists: number;
  new_tracks: number;
  new_albums: number;
  new_artists: number;
};

export type {
  getItemsArgs,
  getActivityArgs,
  getInterestArgs,
  Track,
  Artist,
  Album,
  Listen,
  SearchResponse,
  PaginatedResponse,
  Ranked,
  ListenActivityItem,
  ListenActivityResponse,
  InterestBucket,
  User,
  Alias,
  ApiKey,
  ApiError,
  Config,
  OIDCIdentity,
  NowPlaying,
  Stats,
  RewindStats,
  ImageList,
  Obsession,
  ObsessionsResponse,
  ImportObsessionItem,
  Playlist,
  PlaylistTrack,
};
