# Deploying to the home server

Two containers run on `10.20.30.12`:

```
browser → web (Caddy, port 8090) ─┬→ client files
                                            └→ api (Go, not published) ─┬→ PostgreSQL 10.20.30.13
                                                                 └→ MinIO 192.168.1.25
```

Films, accounts, lists and progress live in PostgreSQL, and film files in MinIO, so containers can be replaced freely. A restart only signs everyone out.

Browsers never talk to MinIO: uploads and playback pass through the `api` container.

## First install

The server needs Docker with the Compose plugin. Images are built there, so its CPU type does not matter.

1. On the home server, check that it can reach both services:

   ```sh
   nc -zv 10.20.30.13 5432
   curl -i http://192.168.1.25:9000/minio/health/live     # expect 200
   ```

   PostgreSQL must also accept the home server in `pg_hba.conf`, and the database user must be able to create tables. If the user does not own the database, run this once inside it: `GRANT USAGE, CREATE ON SCHEMA public TO your_user;`

2. From this folder on your computer, copy the project (replace `USER`):

   ```sh
   rsync -av --exclude node_modules --exclude build --exclude .svelte-kit --exclude .env ./ USER@10.20.30.12:cinematheque/
   ```

3. On the server, create the settings:

   ```sh
   cd ~/cinematheque
   cp .env.example .env
   chmod 600 .env
   nano .env          # ADMIN_PASSWORD, DB_USER, DB_PASSWORD, S3_ACCESS_KEY, S3_SECRET_KEY
   ```

4. Start it. Tables are created on the first start:

   ```sh
   docker compose up -d --build --wait
   ```

Open http://10.20.30.12:8090 and sign in as `herbst`. The password in `.env` is only read while no admin exists, so you can delete it afterwards. Add other people under **Admin → Users**.

## Film details

Choosing a video in **Add movie** fills in the form from Wikipedia. Name files like `Diary of a Wimpy Kid 2010.mp4`; the year helps to find the right film. The server needs internet access for this, and viewers need it to see the posters.

## Subtitles

Open **Admin → Movies → Edit** and go to **Subtitles** to upload an SRT or VTT file, or search OpenSubtitles. If the words come too early or late, correct the timing in the player's settings; each browser remembers its own correction.

## Everyday commands

```sh
docker compose ps                      # both should say "healthy"
docker compose logs -f api
docker compose up -d --build --wait    # after copying a new version
docker compose down                    # data stays in PostgreSQL and MinIO
```

Lost the admin password? This prints a new one:

```sh
docker compose exec api /server reset-password herbst
docker compose restart api             # signs out anyone still using the old one
```

## Security

- Every page, picture and video needs a signed-in account. Only the admin can create accounts, and new ones are viewers.
- Port 8090 is plain HTTP. Keep it on a trusted LAN or VPN such as Tailscale, and do not forward it to the internet. `SECURE_COOKIES=true` stops sign-in from working at this address.
- For visitors from outside, use Cloudflare Tunnel with the service `http://10.20.30.12:8090`, and turn on **Always Use HTTPS** in Cloudflare. Failed sign-ins are counted per visitor. Cloudflare's Free plan refuses uploads over 100 MB, so add films at the address above instead.

- Give the MinIO key access to the `cinematic` bucket only, and leave the bucket private.
- The link to MinIO is plain HTTP unless `CINEMATHEQUE_S3_TLS` is `true`.

## Backups

Back up both halves together: `pg_dump` for the `cinematic` database, and the `cinematic` bucket. File names in the bucket are random; the database says which film each belongs to.
