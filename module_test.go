package autodns_test

import (
	"fmt"
	"testing"

	caddyautodns "github.com/KlettIT/caddy-autodns"

	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	"github.com/libdns/autodns"
	"github.com/libdns/autodns/sdk"
)

func TestUnmarshalCaddyFile(t *testing.T) {
	tests := []struct {
		config          string
		expectedUser    string
		expectedPass    string
		expectedContext string
	}{
		{
			config: `autodns {
			username theusername
			password secretpassword
		}`,
			expectedUser:    "theusername",
			expectedPass:    "secretpassword",
			expectedContext: "",
		},
		{
			config: `autodns {
			username someuser
			password somepassword
			context 123
		}`,
			expectedUser:    "someuser",
			expectedPass:    "somepassword",
			expectedContext: "123",
		},
	}

	for i, tc := range tests {
		t.Run(fmt.Sprintf("test case %d", i), func(t *testing.T) {
			// given
			dispenser := caddyfile.NewTestDispenser(tc.config)
			p := caddyautodns.Provider{&autodns.Provider{Client: &sdk.SDK{}}}
			// when
			err := p.UnmarshalCaddyfile(dispenser)
			// then
			if err != nil {
				t.Errorf("UnmarshalCaddyfile failed with %v", err)
				return
			}

			if tc.expectedUser != p.Provider.Client.Username {
				t.Errorf("Expected Username to be '%s' but got '%s'", tc.expectedUser, p.Provider.Client.Username)
			}

			if tc.expectedPass != p.Provider.Client.Password {
				t.Errorf("Expected Password to be '%s' but got '%s'", tc.expectedPass, p.Provider.Client.Password)
			}

			if tc.expectedContext != "" {
				if tc.expectedContext != p.Provider.Client.Context {
					t.Errorf("Expected Context to be '%s' but got '%s'", tc.expectedContext, p.Provider.Client.Context)
				}
			} else {
				if p.Provider.Client.Context != "" {
					t.Errorf("Expected Context to be empty but got '%s'", p.Provider.Client.Context)
				}
			}
		})
	}
}
