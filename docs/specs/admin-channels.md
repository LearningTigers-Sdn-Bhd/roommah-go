# Platform admin Channels tab

**Scope:** [Channels](../features.md), platform support

## Source in Estatell

- `docs/21-channels/07-admin-channels-tab.md`
- `tests/Feature/Channels/AdminChannelsTabTest.php`
- `tests/Feature/Channels/SaveChannelMappingTest.php`

## Behaviour

- Platform admins open a property's Channels tab next to Features. The tab and its routes return 404 with Channel Manager off. Writes require support two-factor authentication when enabled.
- Show Channex sync status, pending changes, pause and last-error details, room and rate mappings, current OTA connections, open alerts, and up to 20 recent booking revisions. Display only the selected property's data.
- Reuse the existing owner actions for queued structure sync and 500-day full refresh, connection testing and creation, mapping, activation and pause, retrying revisions, and closing alerts. The full-refresh cooldown applies to support too.
- Support follows the same connect, map and activate sequence. Use the hotel's OTA identifier or Airbnb listing ID and the existing Channex connection configuration. No credential input or storage is added.
- Channex fakes cover both views and writes. This support interface adds no money rules.
