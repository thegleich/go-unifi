package unifi_test

import (
	"encoding/json"
	"reflect"
	"testing"

	"github.com/filipowm/go-unifi/unifi"
)

func TestSettingMdnsUnmarshalJSON(t *testing.T) {
	t.Parallel()

	for n, c := range map[string]struct {
		expected func(s *unifi.SettingMdns)
		json     string
	}{
		"enabled for all networks": {
			expected: func(s *unifi.SettingMdns) {
				s.Mode = "all"
				s.EnabledFor = "all"
				s.EnabledForNetworkIDs = []string{}
				s.CustomServices = []unifi.SettingMdnsCustomServices{}
				s.PredefinedServices = []unifi.SettingMdnsPredefinedServices{}
			},
			json: `{ "mode": "all", "enabled_for": "all", "custom_services": [], "predefined_services": [], "enabled_for_network_ids": [] }`,
		},
		"enabled for some networks": {
			expected: func(s *unifi.SettingMdns) {
				s.EnabledFor = "some"
				s.EnabledForNetworkIDs = []string{"a", "b"}
			},
			json: `{ "enabled_for": "some", "enabled_for_network_ids": ["a", "b"] }`,
		},
	} {
		t.Run(n, func(t *testing.T) {
			t.Parallel()

			var expected unifi.SettingMdns
			c.expected(&expected)
			var actual unifi.SettingMdns
			err := json.Unmarshal(([]byte)(c.json), &actual)
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(expected, actual) {
				t.Fatalf("not equal:\nexpected: %#v\nactual: %#v", expected, actual)
			}
		})
	}
}
