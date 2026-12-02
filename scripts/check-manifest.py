import json, sys

# Checks the manifest the built binary prints (protojson field names).
m = json.load(open(sys.argv[1]))
# Bloem Server retires silo.watchprovider.trakt and binds it to Silo's archived
# repository, so this build must never claim it.
assert m['pluginId'] == 'bloem.watchprovider.trakt'
assert len(m['checksum']) == 64

assert [c['type'] for c in m['capabilities']] == ['watch_sync_provider.v1']
cap = m['capabilities'][0]
assert cap['id'] == 'trakt'
assert not cap.get('configSchema'), 'device-code providers take no per-connection settings'
d = cap['watchSyncProvider']
assert d['authMethods'] == ['WATCH_SYNC_AUTH_METHOD_DEVICE_CODE']
assert d['maxBatchSize'] == 100
assert all(d.get(k, False) for k in ['importWatched', 'importProgress', 'exportWatched', 'exportUnwatched', 'importFavorites', 'exportFavorites', 'removeFavorites', 'importWatchlist', 'exportWatchlist', 'removeWatchlist', 'scrobblePlayback', 'importRatings', 'exportRatings', 'syncDropped'])

# The Trakt API app is install-wide; the client secret is a secret field.
schemas = m['globalConfigSchema']
assert [s['key'] for s in schemas] == ['app']
assert schemas[0]['required'] is True
fields = {f['key']: f for f in schemas[0]['adminForm']['fields']}
assert set(fields) == {'client_id', 'client_secret'}
assert fields['client_secret'].get('secret') is True
assert not fields['client_id'].get('secret')

assert {(p['os'], p['arch']) for p in m['supportedPlatforms']} == {('linux', 'amd64'), ('linux', 'arm64'), ('darwin', 'arm64')}
p = m['presentation']
assert p['publisherName'] == 'Bloem Studios' and p['licenseSpdx'] == 'AGPL-3.0-only'
print('Manifest valid: one device-code Trakt watch-sync capability and an install-wide Trakt app setting.')
