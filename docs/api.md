# Relic HTTP API

Everything is under `/api`. Every route except `signup`, `login` and `logout` needs the session cookie (`relic_session`, HttpOnly, SameSite=Lax) set by login. A request for something you do not own gets the same `404` as something that does not exist.

Errors always look like this:

```json
{ "error": { "code": "not_found", "message": "file not found" } }
```

Ordinary routes time out after 60 seconds. Uploads, job streams and downloads are exempt.

## Auth

| Route | Body | Returns |
|---|---|---|
| `POST /auth/signup` | `{email, password}` | `201 {id, email}` and the session cookie |
| `POST /auth/login` | `{email, password}` | `200 {id, email}` and the session cookie |
| `POST /auth/logout` | | clears the cookie |
| `GET /me` | | `200 {id, email}` |

## Shoots (a batch of uploads)

| Route | Notes |
|---|---|
| `GET /shoots` | The user's shoots, newest first: `id, name, file_count, total_size` (uploaded bytes), `files_archived, stored_size` (bytes on disk), `cover_ids` (up to 3 recent archived files that have a preview), `archived_at?`. |
| `POST /shoots` | `{name}` → the new shoot. |
| `GET /shoots/{id}` | Shoot detail. `files[]` has one entry per upload: `FileID` (the upload), `Archived`, and `ArchivedID`, which is the id the `/files/{id}/…` routes take. Plus `files_total`, `files_archived`, `original_bytes`, `stored_bytes`, `compression_pct`. |
| `GET /shoots/{id}/timeline` | Uploads ordered by capture time, with EXIF fields. |
| `DELETE /shoots/{id}` | |
| `POST /shoots/{id}/files` | `multipart/form-data`, field `files`, any number of parts. Limits: 200 files and 2 GiB per shoot (`413 quota_exceeded`). |

## Archiving

| Route | Notes |
|---|---|
| `POST /shoots/{id}/archive` | `202 {job_id}`. Archives every upload not archived yet. `409 already_archived` if there is nothing left, `409 in_progress` if a job for this shoot is running. Safe to retry. |
| `GET /jobs/{id}` | `{id, state: running\|done\|error, done, total, error?}` |
| `GET /jobs/{id}/events` | Server-sent events, one `data:` line with the same JSON every 200 ms until done or error. |
| `POST /shoots/{id}/verify` | Re-checks every archived file of the shoot: the stored object's hash, then a full restore compared with the original's SHA-256. `{files_checked, corrupted, healthy, results[]}`. |

Job state lives in memory: after a restart `GET /jobs/{id}` is `404`. Start archiving again; it picks up where it stopped.

## Library

| Route | Notes |
|---|---|
| `GET /files` | The user's archived files, newest first. Query: `q` (matches filename or shoot name, literal text), `shoot` (shoot id), `limit` (1-200, default 60), `before` (cursor). Returns `{files[], next}`; pass `next` as `before` for the next page, `""` means no more. Each file: `id, shoot_id, shoot_name, filename, size, stored_size, codec, archived_at, camera_model?`. `400 bad_cursor` for a cursor Relic did not issue. |
| `GET /stats` | `{library: {files_archived, original_bytes, stored_bytes, saved_bytes, saved_by_duplicates, saved_by_compression, duplicate_files}, disk?: {free_bytes, total_bytes}}`. `stored_bytes` counts each unique object once. `original_bytes - saved_bytes = stored_bytes`. |
| `GET /files/{id}/download` | The original file, byte for byte. The restored bytes are checked against the original's SHA-256 before anything is sent; a mismatch is `500 integrity_error` and no file bytes. `X-Relic-Verified: original` (or `object-only` for files archived before the original hash was recorded). |
| `GET /files/{id}/thumbnail?size=320\|1280` | JPEG preview, upright per EXIF orientation. 320 is made while archiving; other sizes are made on first request and cached. RAW files use the camera's embedded preview. `404 no_thumbnail` for formats Relic cannot preview yet (HEIC, video). `400 bad_size` for other sizes. Cacheable (`immutable`). |

## Not built yet (P1 remainder)

Activity feed, health-check schedule and history, settings, per-job byte and duplicate breakdown, raising the shoot caps, resumable uploads, HEIC and video previews.
