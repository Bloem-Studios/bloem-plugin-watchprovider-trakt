package main

import (
	_ "embed"

	"github.com/Bloem-Studios/bloem-plugin-sdk/pkg/pluginsdk/runtime"
	"github.com/Bloem-Studios/bloem-plugin-watchprovider-trakt/provider"
)

// version is the release version; builds may override it with
// -ldflags "-X main.version=...".
var version = "0.3.2"

//go:embed manifest.json
var manifestJSON []byte

func main() {
	server := provider.NewServer(nil, version)
	runtime.ServeManifestWithOptions(manifestJSON, version, runtime.CapabilityServers{
		WatchSyncProvider: server,
	}, runtime.WithWatchSyncDeviceAuthorization(server.DeviceAuthorization()))
}
