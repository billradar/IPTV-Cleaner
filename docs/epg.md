# XMLTV output

Set optional epg_sources in config.json (up to eight public HTTP(S) XMLTV or gzip XMLTV sources). The service downloads and merges guides after each successful M3U refresh. Matches are restricted to explicit tvg-id values; first configured source wins collisions for the same channel/start. Expired programmes and programmes more than 14 days ahead are removed. XMLTV timestamps lacking a zone are interpreted as UTC. Output: GET /epg.xml using the same Bearer token as /best.m3u. XMLTV and M3U are individually atomic but not transactional together; failed EPG fetch retains previous EPG, potentially stale. Set the guide URL explicitly in the player. Namespace-dependent XML fragments, fuzzy mappings and per-country guides are not yet supported.

Audit update: aggregate input is capped at 100,000 channel/programme records; older or mismatched guide snapshots are withheld rather than served against a newer M3U. The two outputs are still not jointly transactional.
