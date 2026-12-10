# Change notes

## Sending to Claude when attachment is slow

Pocket waits for the first terminal screen before accepting input on a new or reused connection. If the native session list is temporarily unavailable or omits the original worker, Pocket retries the lookup once within a bounded time. Sending requires a matching session, background job and process generation. A confirmed change stops the action immediately.

The full checks passed. Regression tests cover delayed readiness, failed lookups, historical workers, replacement workers and single delivery. A separate Claude session on the updated local controller recorded one user message and replied with the expected code. Physical phone access remains unverified.

## Start a chat with photos and files

The first message can contain photos or files with or without text. The composer previews common images and lets the user remove attachments before sending. Uploads use the device and directory selected at submission. A failed upload keeps the draft for retry. The native session starts only after all selected files have uploaded.

Both editions passed make check. An isolated HTTP and WebSocket integration test delivered a PNG in the initial create request to a recording provider. Chinese and English 390px Chrome checks covered selection, removal, upload limits, partial failure, retry in a different workspace, duplicate taps, navigation during upload, unknown results, and a text-only message.

Deployed to the local controller with its existing signing identity. The first restart left the mobile HTTPS endpoint returning 502. Reloading the Pocket LaunchAgent restored service after launchd reported it could not update the job’s lightweight code requirement. Both execution devices reconnected with all previously indexed sessions and live execution identities retained. The deployed shell and entry assets matched the build. A 390px browser verified the photo controls at the mobile HTTPS endpoint. A separate real Codex chat started with a PNG as its only input and returned the random code printed in the image. The completed test chat was hidden. Physical iPhone camera capture was not tested.

## Persistent browser login and visible recovery

Removed the fixed 30-day browser-login deadline. Token and one-time QR logins now
create persistent grants; authenticated requests renew browser cookie retention.
Still-valid legacy logins upgrade on use, while expired and revoked grants remain
invalid. Logout and browser-access revocation retain their existing semantics.

The first screen explains legacy expiry, invalid access, missing browser login
data, or explicit logout. Network/storage failures keep retrying instead of
silently signing out. Browser management labels persistent logins as long-lived.

Validation: both repositories passed `make check` (Go vet/race tests and frontend
build/tests); 18 synthetic 390px Chrome checks covered both languages, initial
login, expiry, revocation, missing cookies, logout, network/storage failures,
live HTTP 401 and expired QR feedback. One existing 500ms takeover fixture timed
out in the first private full run; the unchanged isolated fixture and full rerun
passed. Physical-phone login retention over time has not been verified.

Deployed to the local controller with the existing persistent signing identity.
Live HTTPS checks verified persistent login, cookie renewal, logout and revocation;
both execution devices reconnected, all pre-update native execution identities
were retained, the native environment was unchanged, and served UI bytes matched
the build. No native agent session was used for auth testing. Physical-phone
retention over time remains unverified.
