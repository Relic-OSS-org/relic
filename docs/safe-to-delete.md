# When is it safe to delete the original?

Relic's promise to the user is: "once Relic says a photo is safe, you can free the space on your phone or card." This page defines exactly what has to be true for that sentence, so the app never says it early.

A file is **safe to delete from its source** only when all of these hold:

1. **It is archived.** An `archived_files` row exists for it (`shoot_file_id` matches the upload).
2. **It was proven identical at archive time.** `EncodeVerified` encoded the file, decoded it again and compared every byte before the object was stored. If a codec could not do that, the generic codec was used instead.
3. **The original's SHA-256 is recorded** (`original_sha256`, set at archive time).
4. **A restore reproduces that hash right now.** Download and the shoot health check both decode the stored object and compare it to `original_sha256`. Until a health check has passed after archiving, the file is "archived", not "safe".

Rows archived before `original_sha256` existed cannot meet rule 4. They are served with `X-Relic-Verified: object-only` and must never be reported as safe to delete.

## What "safe" does not cover

- **One copy.** Relic keeps the photo on one disk. If the disk dies, the photo is gone. The app must say so next to the "safe" message, and recommend a second copy (external drive or the parity tool in PR #6, which protects against bit rot, not a dead disk).
- **Metadata Relic does not store.** The file's bytes are preserved exactly. Anything held only by the phone's gallery app (albums, edits, favourites) is not.

## Not built yet

There is no endpoint that returns this state per file. The pieces exist (rules 1-4 are all checkable today); the missing piece is `GET /shoots/{id}` returning `safe_to_delete` per file, and the UI wording on the "Done" screen. Until then the UI must not use the phrase.
