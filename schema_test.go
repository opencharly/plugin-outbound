package outbound

import (
	"testing"

	"github.com/opencharly/sdk/plugintest"
)

func TestTheOnlyWayOutIsTheInternet(t *testing.T) {
	plugintest.Schema(t, map[string]map[string]bool{
		"#OutboundType.key":  {`"internet"`: true, `"lan"`: false},
		"#OutboundType.need": {`{}`: true, `{"address":"1.1.1.1"}`: false, `{"exclusive":true}`: false},
		"#OutboundType.use":  {`{}`: true, `{"default":"internet"}`: false},
	})
}
