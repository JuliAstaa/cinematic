CREATE TABLE users (
	id            text PRIMARY KEY,
	username      text NOT NULL UNIQUE,
	name          text NOT NULL,
	email         text NOT NULL,
	role          text NOT NULL CHECK (role IN ('admin', 'viewer')),
	avatar        text NOT NULL,
	created_at    timestamptz NOT NULL,
	password_hash text NOT NULL
);

CREATE TABLE movies (
	id             text PRIMARY KEY,
	title          text NOT NULL,
	original_title text NOT NULL,
	overview       text NOT NULL,
	release_year   integer NOT NULL,
	runtime        integer NOT NULL,
	genres         text[] NOT NULL,
	director       text NOT NULL,
	cast_members   text[] NOT NULL,
	rating         double precision NOT NULL,
	poster_url     text NOT NULL,
	backdrop_url   text NOT NULL,
	added_at       timestamptz NOT NULL,
	featured       boolean NOT NULL,
	play_count     integer NOT NULL
);
CREATE INDEX movies_added_at ON movies (added_at DESC);
CREATE UNIQUE INDEX movies_one_featured ON movies (featured) WHERE featured;

CREATE TABLE media_files (
	id           text PRIMARY KEY,
	movie_id     text NOT NULL UNIQUE REFERENCES movies ON DELETE CASCADE,
	filename     text NOT NULL,
	format       text NOT NULL,
	resolution   text NOT NULL,
	video_codec  text NOT NULL,
	audio_codec  text NOT NULL,
	file_size    bigint NOT NULL,
	storage_path text NOT NULL,
	status       text NOT NULL
);

CREATE TABLE watchlist (
	id       text PRIMARY KEY,
	user_id  text NOT NULL REFERENCES users ON DELETE CASCADE,
	movie_id text NOT NULL REFERENCES movies ON DELETE CASCADE,
	added_at timestamptz NOT NULL,
	UNIQUE (user_id, movie_id)
);

CREATE TABLE watch_progress (
	id               text PRIMARY KEY,
	user_id          text NOT NULL REFERENCES users ON DELETE CASCADE,
	movie_id         text NOT NULL REFERENCES movies ON DELETE CASCADE,
	current_position double precision NOT NULL,
	duration         double precision NOT NULL,
	last_watched_at  timestamptz NOT NULL,
	UNIQUE (user_id, movie_id)
);

CREATE TABLE activity (
	id      text PRIMARY KEY,
	kind    text NOT NULL,
	message text NOT NULL,
	actor   text NOT NULL,
	at      timestamptz NOT NULL
);
CREATE INDEX activity_at ON activity (at DESC);
