package autodns

import (
	"github.com/caddyserver/caddy/v2"
	"github.com/caddyserver/caddy/v2/caddyconfig/caddyfile"
	libdnsautodns "github.com/libdns/autodns"
	"github.com/libdns/autodns/sdk"
)

// Provider lets Caddy read and manipulate DNS records hosted by this DNS provider.
type Provider struct{ *libdnsautodns.Provider }

func init() {
	caddy.RegisterModule(Provider{})
}

// CaddyModule returns the Caddy module information.
func (Provider) CaddyModule() caddy.ModuleInfo {
	return caddy.ModuleInfo{
		ID:  "dns.providers.autodns",
		New: func() caddy.Module { return &Provider{&libdnsautodns.Provider{Client: &sdk.SDK{}}} },
	}
}

// Provision sets up the module. Implements caddy.Provisioner.
func (p *Provider) Provision(ctx caddy.Context) error {
	replacer := caddy.NewReplacer()
	p.Provider.Client.Username = replacer.ReplaceAll(p.Provider.Client.Username, "")
	p.Provider.Client.Password = replacer.ReplaceAll(p.Provider.Client.Password, "")
	p.Provider.Client.Endpoint = replacer.ReplaceAll(p.Provider.Client.Endpoint, "")
	p.Provider.Client.Context = replacer.ReplaceAll(p.Provider.Client.Context, "")
	return nil
}

// UnmarshalCaddyfile sets up the DNS provider from Caddyfile tokens. Syntax:
//
//	providername [<api_token>] {
//	    api_token <api_token>
//	}
func (p *Provider) UnmarshalCaddyfile(d *caddyfile.Dispenser) error {
	for d.Next() {
		if d.NextArg() {
			p.Provider.Client.Username = d.Val()
		}
		if d.NextArg() {
			p.Provider.Client.Password = d.Val()
		}
		if d.NextArg() {
			p.Provider.Client.Endpoint = d.Val()
		}
		if d.NextArg() {
			p.Provider.Client.Context = d.Val()
		}
		if d.NextArg() {
			return d.ArgErr()
		}
		for nesting := d.Nesting(); d.NextBlock(nesting); {
			switch d.Val() {
			case "username":
				if p.Provider.Client.Username != "" {
					return d.Err("Username already set")
				}
				if d.NextArg() {
					p.Provider.Client.Username = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "password":
				if p.Provider.Client.Password != "" {
					return d.Err("Password already set")
				}
				if d.NextArg() {
					p.Provider.Client.Password = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "endpoint":
				if p.Provider.Client.Endpoint != "" {
					return d.Err("Endpoint already set")
				}
				if d.NextArg() {
					p.Provider.Client.Endpoint = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			case "context":
				if p.Provider.Client.Context != "" {
					return d.Err("Context already set")
				}
				if d.NextArg() {
					p.Provider.Client.Context = d.Val()
				}
				if d.NextArg() {
					return d.ArgErr()
				}
			default:
				return d.Errf("unrecognized subdirective '%s'", d.Val())
			}
		}
	}
	if p.Provider.Client.Username == "" {
		return d.Err("missing username")
	}
	if p.Provider.Client.Password == "" {
		return d.Err("missing password")
	}
	return nil
}

// Interface guards
var (
	_ caddyfile.Unmarshaler = (*Provider)(nil)
	_ caddy.Provisioner     = (*Provider)(nil)
)
