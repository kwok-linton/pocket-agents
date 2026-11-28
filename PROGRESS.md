# Change notes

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

Deployment: local controller update follows the existing persistent signing and
service-install workflow. No native agent session was used for auth testing.
