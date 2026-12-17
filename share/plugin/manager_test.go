package plugin

import (
	"strings"
	"testing"
)

func TestNullInitForeignTypeUnimplemented(t *testing.T) {
	foreign := []PluginInit{
		NewNullInitContextPlugin("c", nil),
		NewNullInitDataPlugin("d", nil),
		NewNullInitProviderPlugin("p", nil),
		NewNullInitAuthProviderPlugin("a", nil),
		NewNullInitEventPlugin("e", nil),
		NewNullInitSchedulerPlugin("s", nil),
	}
	for _, p := range foreign {
		if p.PluginType() != EventPluginType {
			_, err := p.InitEventPlugin("x", nil)
			if err == nil || !strings.Contains(err.Error(), "unimplemented") {
				t.Fatalf("%s InitEventPlugin: %v", p.Name(), err)
			}
		}
		if p.PluginType() != SchedulerPluginType {
			_, err := p.InitSchedulerPlugin("x", nil)
			if err == nil || !strings.Contains(err.Error(), "unimplemented") {
				t.Fatalf("%s InitSchedulerPlugin: %v", p.Name(), err)
			}
		}
		if p.PluginType() != DataPluginType {
			_, err := p.InitDataPlugin("x", nil)
			if err == nil || !strings.Contains(err.Error(), "unimplemented") {
				t.Fatalf("%s InitDataPlugin: %v", p.Name(), err)
			}
		}
	}
}
