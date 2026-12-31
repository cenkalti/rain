# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [2.5.10] - 2026-12-30

### Fixed

- Stopping a torrent while it connects to a UDP tracker no longer fails the announces
  of other torrents that wait for the same connection.
- A torrent tries other ports when its port is used by something else on the host.
  Previously it ran without accepting incoming peers, also after a restart.

## [2.5.9] - 2026-12-27

### Fixed

- A torrent no longer stops announcing to a UDP tracker for good when another torrent
  that uses the same tracker is stopped while connecting to it.
- An announce to a UDP tracker no longer fails at random after the tracker accepts
  the connection.

## [2.5.8] - 2026-12-27

### Security

- Torrents with a negative file length are rejected. A padding file with a negative
  length made the process use memory without limit.

### Fixed

- Magnet links generated for a torrent keep the order of the tracker tiers.
  Tiers with a single tracker moved before the tiers with more than one.
- The tracker id sent back to an HTTP tracker is escaped. Announces failed or had wrong
  parameters if it contained a space or another special character.
- A gzipped blocklist is loaded with any content type. Only `application/x-gzip` worked,
  while many servers send `application/gzip` or `application/octet-stream`.
- A tracker that sends no announce interval, or a very short one, no longer makes
  Rain announce in a loop. Without an interval it announces every 30 minutes, and
  never more often than `tracker-min-announce-interval`.

## [2.5.7] - 2026-12-27

### Security

- Malformed data from peers, trackers and torrent files can no longer crash the
  process with deep nesting, or make it allocate gigabytes of memory by declaring
  a long string.
- Malformed DHT packets can no longer make the process allocate gigabytes of
  memory. Set `dht-enabled` to `false` if you cannot upgrade.

## [2.5.6] - 2026-12-26

### Fixed

- Peers with a host name instead of an IP address in the dictionary peer list of
  an HTTP tracker are skipped. Rain connected to the local host for them.
- Our own external IP address is removed from dictionary peer lists too.
- IPv6 peers are ignored. IPv6 is not supported, but one IPv6 peer at a time could
  still get into the address list and be dialed.

## [2.5.5] - 2026-12-25

### Fixed

- Tracker failure responses with an integer `retry in` are decoded. The failure
  reason was lost and the requested wait was ignored.
- `retry in` sent by a tracker no longer delays the other trackers in its tier,
  and is limited to 24 hours.
- All trackers in a tier are tried in turn while they are failing. After the last
  one failed, only the first one was tried.

## [2.5.4] - 2026-12-25

### Fixed

- `announce` of a torrent file is used if `announce-list` has no usable tracker.
  Such a torrent was added without any trackers.
- Magnet links with a lower-case base32 info hash are accepted.
- Magnet links with a base32 info hash that decodes to fewer than 20 bytes are
  rejected. The missing bytes were filled with zeros.

## [2.5.3] - 2026-12-23

### Fixed

- `Session.Close()` no longer hangs if the DHT node is delivering peers from an
  incoming announce during shutdown.

## [2.5.2] - 2026-11-28

### Fixed

- HTTP tracker announces no longer percent-encode the unreserved characters
  (`A-Z a-z 0-9 - . _ ~`) of `peer_id`, like common clients. Some private
  trackers rejected announces whose peer id client prefix was encoded with
  HTTP 403. `info_hash` is still encoded byte by byte.
- The `stopped` event announce reports the bytes left at the time the torrent
  is stopped. It reported the full torrent length, even for a completed
  download.
- `Stats()` of a stopped torrent reports the bytes completed. It reported 0,
  even for a completed download.

## [2.5.1] - 2026-11-07

### Fixed

- Torrents named `.` or `..` are rejected, and file storage refuses paths outside
  of its root directory. Such a torrent that is already in the session database
  is dropped at startup; its data stays on disk.

## [2.5.0] - 2026-11-07

### Added

- Public `storage` package, so `Config.CustomStorage` can be implemented outside
  of Rain. Storage may also implement `storage.Preparer` to receive the torrent's
  file layout before files are opened, and `storage.Remover` to delete its own
  data. `File.ReadAt` may return `storage.ErrNotWritten` so verification treats
  the piece as missing.

### Changed

- If deleting a torrent's data fails, `RemoveTorrent` returns the error and the
  torrent stays in the session in stopped state, so the removal can be retried.
  Previously the torrent was removed anyway.
- `RemoveTorrent` no longer deletes anything under `data-dir` for torrents using
  custom storage.

### Fixed

- Stopping a torrent during allocation no longer leaks open files or keeps
  creating the remaining files.

## [2.4.5] - 2026-11-01

### Fixed

- `rain server` and `rain client` no longer crash with a stack overflow when
  built with `GOEXPERIMENT=jsonv2`. The JSON-RPC library is replaced with
  `github.com/creachadair/jrpc2`; clients and servers of earlier versions
  remain compatible. (#256)

## [2.4.4] - 2026-10-19

### Fixed

- Announces to a UDP tracker that stops responding now give up after two
  minutes, so the next tracker in the tier is tried, instead of retrying
  forever. Retries also stop sending an expired connection ID.

## [2.4.3] - 2026-10-10

### Added

- Support plain address ranges, PeerGuardian/P2P and eMule `ipfilter.dat`
  formats in the IP blocklist, in addition to CIDR.

## [2.4.2] - 2026-10-03

### Changed

- Building requires Go 1.26.
- The macOS release is a universal binary that runs natively on Apple Silicon.
- Homebrew installs from a cask instead of a formula. Existing formula installs
  are migrated on `brew update`.

### Fixed

- Data race on a torrent's bitfield when a session closes while the torrent is
  verifying.
- The console no longer requests stats for every row when the visible columns
  don't need them.

## [2.4.1] - 2026-09-21

### Fixed

- Removing a running torrent now announces the "stopped" event to its trackers,
  so they receive the final upload/download counts.

## [2.4.0] - 2026-08-09

### Added

- "sequential" option for downloading pieces in order instead of rarest-first.

### Changed

- Building requires Go 1.25.

### Fixed

- Hybrid magnet links with both v1 and v2 info hashes are now recognized
  correctly.

### Security

- Reject tar entries that escape the destination directory in the
  `/move-torrent` endpoint (tar slip).

## [2.3.0] - 2026-02-07

### Added

- Padding size field in torrent stats and RPC response.

### Changed

- Path expansion now uses `$HOME` instead of `~`.
  Update config files to use `$HOME/path` instead of `~/path`.
  Example: `~/rain/config.yaml` becomes `$HOME/rain/config.yaml`.

## [2.2.0] - 2025-02-02

### Added

- "CustomStorage" field to Config struct for overriding default file storage provider.

## [2.1.0] - 2025-01-02

### Added

- "keep-data" option to RemoveTorrent command.

## [2.0.0] - 2024-12-20

### Changed

- Change field names in the config.yaml file.
  Previously, fields were parsed as lowercase strings. Now, they are dash-separated.
  Example: "portbegin" becomes "port-begin".

