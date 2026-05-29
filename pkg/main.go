// Command gpx_e6data is the e6data Grafana backend data source plugin binary.
// Grafana launches it over the plugin SDK's gRPC transport; datasource.Manage
// handles instance lifecycle, serving, and graceful shutdown.
package main

import (
	"os"

	"github.com/grafana/grafana-plugin-sdk-go/backend/datasource"
	"github.com/grafana/grafana-plugin-sdk-go/backend/log"

	"github.com/e6data/e6data-grafana-datasource/pkg/plugin"
)

// pluginID must match src/plugin.json's "id".
const pluginID = "e6data-queryengine-datasource"

func main() {
	if err := datasource.Manage(pluginID, plugin.NewDatasource, datasource.ManageOpts{}); err != nil {
		log.DefaultLogger.Error("failed to start e6data data source", "error", err.Error())
		os.Exit(1)
	}
}
