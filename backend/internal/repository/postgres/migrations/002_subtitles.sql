CREATE TABLE subtitles (
	id        text PRIMARY KEY,
	movie_id  text NOT NULL REFERENCES movies ON DELETE CASCADE,
	language  text NOT NULL,
	filename  text NOT NULL,
	online_id text NOT NULL,
	added_at  timestamptz NOT NULL,
	cues      text NOT NULL -- JSON
);
CREATE INDEX subtitles_movie ON subtitles (movie_id, added_at);
