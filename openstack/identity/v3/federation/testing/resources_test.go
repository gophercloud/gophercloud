package testing

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/internal/ptr"
	"github.com/gophercloud/gophercloud/v2/openstack/identity/v3/federation"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
	"github.com/gophercloud/gophercloud/v2/testhelper/client"
)

func TestFederationResourceIDEscaping(t *testing.T) {
	ctx := t.Context()
	tests := []struct {
		name string
		path string
		run  func(*gophercloud.ServiceClient) error
	}{
		{
			name: "identity provider",
			path: "/OS-FEDERATION/identity_providers/ACME%23EU",
			run: func(c *gophercloud.ServiceClient) error {
				return federation.DeleteIdentityProvider(ctx, c, "ACME#EU").ExtractErr()
			},
		},
		{
			name: "mapping",
			path: "/OS-FEDERATION/mappings/ACME%23EU",
			run: func(c *gophercloud.ServiceClient) error {
				return federation.DeleteMapping(ctx, c, "ACME#EU").ExtractErr()
			},
		},
		{
			name: "protocol collection",
			path: "/OS-FEDERATION/identity_providers/ACME%23EU/protocols",
			run: func(c *gophercloud.ServiceClient) error {
				_, err := federation.ListProtocols(c, "ACME#EU").AllPages(ctx)
				return err
			},
		},
		{
			name: "protocol",
			path: "/OS-FEDERATION/identity_providers/ACME%23EU/protocols/oidc%3Fdev",
			run: func(c *gophercloud.ServiceClient) error {
				return federation.DeleteProtocol(ctx, c, "ACME#EU", "oidc?dev").ExtractErr()
			},
		},
		{
			name: "service provider",
			path: "/OS-FEDERATION/service_providers/corp%23eu",
			run: func(c *gophercloud.ServiceClient) error {
				return federation.DeleteServiceProvider(ctx, c, "corp#eu").ExtractErr()
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fakeServer := th.SetupHTTP()
			defer fakeServer.Teardown()

			fakeServer.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
				th.CheckEquals(t, tt.path, r.URL.EscapedPath())
				th.CheckEquals(t, "", r.URL.RawQuery)
				if r.Method == http.MethodGet {
					w.Header().Set("Content-Type", "application/json")
					fmt.Fprint(w, `{"protocols":[]}`)
					return
				}
				w.WriteHeader(http.StatusNoContent)
			})

			th.AssertNoErr(t, tt.run(client.ServiceClient(fakeServer)))
		})
	}
}

const identityProviderOutput = `
{
	"identity_provider": {
		"authorization_ttl": 30,
		"domain_id": "1789d1",
		"description": "Stores ACME identities",
		"enabled": true,
		"id": "ACME",
		"links": {
			"protocols": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols",
			"self": "http://example.com/OS-FEDERATION/identity_providers/ACME"
		},
		"remote_ids": ["acme_id_1", "acme_id_2"]
	}
}`
const updatedIdentityProviderOutput = `
{
	"identity_provider": {
		"authorization_ttl": 15,
		"domain_id": "1789d1",
		"description": "Updated ACME identities",
		"enabled": false,
		"id": "ACME",
		"links": {
			"protocols": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols",
			"self": "http://example.com/OS-FEDERATION/identity_providers/ACME"
		},
		"remote_ids": []
	}
}`

var expectedIdentityProvider = &federation.IdentityProvider{
	AuthorizationTTL: ptr.To(30),
	DomainID:         "1789d1",
	Description:      ptr.To("Stores ACME identities"),
	Enabled:          true,
	ID:               "ACME",
	Links: map[string]any{
		"protocols": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols",
		"self":      "http://example.com/OS-FEDERATION/identity_providers/ACME",
	},
	RemoteIDs: []string{"acme_id_1", "acme_id_2"},
}

func TestListIdentityProviders(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "Accept", "application/json")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{
			"enabled": "false",
			"id":      "ACME",
		})
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintf(w, `{"identity_providers":[%s],"links":{"next":null,"previous":null}}`,
			`{"authorization_ttl":null,"domain_id":"1789d1","description":null,"enabled":true,"id":"ACME","links":{"self":"http://example.com/OS-FEDERATION/identity_providers/ACME"},"remote_ids":["acme_id_1","acme_id_2"]}`)
	})

	listOpts := federation.ListIdentityProvidersOpts{
		ID:      "ACME",
		Enabled: gophercloud.Disabled,
	}
	allPages, err := federation.ListIdentityProviders(client.ServiceClient(fakeServer), listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	identityProviders, err := federation.ExtractIdentityProviders(allPages)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(identityProviders))
	th.CheckEquals(t, (*int)(nil), identityProviders[0].AuthorizationTTL)
	th.CheckEquals(t, "1789d1", identityProviders[0].DomainID)
	th.CheckEquals(t, (*string)(nil), identityProviders[0].Description)
	th.CheckEquals(t, true, identityProviders[0].Enabled)
	th.CheckEquals(t, "ACME", identityProviders[0].ID)
	th.CheckDeepEquals(t, map[string]any{
		"self": "http://example.com/OS-FEDERATION/identity_providers/ACME",
	}, identityProviders[0].Links)
	th.CheckDeepEquals(t, []string{"acme_id_1", "acme_id_2"}, identityProviders[0].RemoteIDs)
}

func TestCreateIdentityProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPut)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"identity_provider": {
				"authorization_ttl": 30,
				"domain_id": "1789d1",
				"description": "Stores ACME identities",
				"enabled": true,
				"remote_ids": ["acme_id_1", "acme_id_2"]
			}
		}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, identityProviderOutput)
	})

	createOpts := federation.CreateIdentityProviderOpts{
		AuthorizationTTL: gophercloud.IntToPointer(30),
		DomainID:         "1789d1",
		Description:      "Stores ACME identities",
		Enabled:          gophercloud.Enabled,
		RemoteIDs:        []string{"acme_id_1", "acme_id_2"},
	}
	actual, err := federation.CreateIdentityProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME", createOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedIdentityProvider, actual)
}

func TestGetIdentityProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, identityProviderOutput)
	})

	actual, err := federation.GetIdentityProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME").Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedIdentityProvider, actual)
}

func TestUpdateIdentityProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPatch)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"identity_provider": {
				"authorization_ttl": 15,
				"description": "Updated ACME identities",
				"enabled": false,
				"remote_ids": []
			}
		}`)
		fmt.Fprint(w, updatedIdentityProviderOutput)
	})

	description := "Updated ACME identities"
	remoteIDs := []string{}
	updateOpts := federation.UpdateIdentityProviderOpts{
		AuthorizationTTL: gophercloud.IntToPointer(15),
		Description:      &description,
		Enabled:          gophercloud.Disabled,
		RemoteIDs:        &remoteIDs,
	}
	updated, err := federation.UpdateIdentityProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME", updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckEquals(t, 15, *updated.AuthorizationTTL)
	th.AssertTrue(t, updated.Description != nil)
	th.CheckEquals(t, "Updated ACME identities", *updated.Description)
	th.CheckEquals(t, false, updated.Enabled)
	th.CheckDeepEquals(t, []string{}, updated.RemoteIDs)
}

func TestDeleteIdentityProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodDelete)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		w.WriteHeader(http.StatusNoContent)
	})

	err := federation.DeleteIdentityProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME").ExtractErr()
	th.AssertNoErr(t, err)
}

func TestIdentityProviderUpdateOptsNullableFields(t *testing.T) {
	actual, err := (federation.UpdateIdentityProviderOpts{}).ToIdentityProviderUpdateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{"identity_provider": {}}`, actual)

	description := ""
	remoteIDs := []string{}
	opts := federation.UpdateIdentityProviderOpts{
		AuthorizationTTL: gophercloud.IntToPointer(-1),
		Description:      &description,
		Enabled:          gophercloud.Disabled,
		RemoteIDs:        &remoteIDs,
	}
	actual, err = opts.ToIdentityProviderUpdateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{
		"identity_provider": {
			"authorization_ttl": null,
			"description": null,
			"enabled": false,
			"remote_ids": []
		}
	}`, actual)

	opts = federation.UpdateIdentityProviderOpts{
		AuthorizationTTL: gophercloud.IntToPointer(0),
	}
	actual, err = opts.ToIdentityProviderUpdateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{
		"identity_provider": {
			"authorization_ttl": 0
		}
	}`, actual)
}

// Keystone filters single-protocol responses down to id, mapping_id and
// links; remote_id_attribute and idp_id are only returned by the list call.
const protocolOutput = `
{
	"protocol": {
		"id": "saml2",
		"links": {
			"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
			"self": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/saml2"
		},
		"mapping_id": "mapping-1"
	}
}`
const updatedProtocolOutput = `
{
	"protocol": {
		"id": "saml2",
		"links": {
			"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
			"self": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/saml2"
		},
		"mapping_id": "mapping-2"
	}
}`

var expectedProtocol = &federation.Protocol{
	ID: "saml2",
	Links: map[string]any{
		"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
		"self":              "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/saml2",
	},
	MappingID: "mapping-1",
}

func TestListProtocols(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME/protocols", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "Accept", "application/json")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"protocols": [
				{
					"id": "saml2",
					"idp_id": "ACME",
					"links": {
						"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
						"self": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/saml2"
					},
					"mapping_id": "mapping-1",
					"remote_id_attribute": "Shib-Identity-Provider"
				},
				{
					"id": "openid",
					"idp_id": "ACME",
					"links": {
						"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
						"self": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/openid"
					},
					"mapping_id": "mapping-2",
					"remote_id_attribute": null
				}
			],
			"links": {"next": null, "previous": null, "self": "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols"}
		}`)
	})

	allPages, err := federation.ListProtocols(client.ServiceClient(fakeServer), "ACME").AllPages(context.TODO())
	th.AssertNoErr(t, err)
	protocols, err := federation.ExtractProtocols(allPages)
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, []federation.Protocol{
		{
			ID:                 "saml2",
			IdentityProviderID: "ACME",
			Links: map[string]any{
				"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
				"self":              "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/saml2",
			},
			MappingID:         "mapping-1",
			RemoteIDAttribute: ptr.To("Shib-Identity-Provider"),
		},
		{
			ID:                 "openid",
			IdentityProviderID: "ACME",
			Links: map[string]any{
				"identity_provider": "http://example.com/OS-FEDERATION/identity_providers/ACME",
				"self":              "http://example.com/OS-FEDERATION/identity_providers/ACME/protocols/openid",
			},
			MappingID: "mapping-2",
		},
	}, protocols)
}

func TestCreateProtocol(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME/protocols/saml2", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPut)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"protocol": {
				"mapping_id": "mapping-1",
				"remote_id_attribute": "Shib-Identity-Provider"
			}
		}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, protocolOutput)
	})

	createOpts := federation.CreateProtocolOpts{
		MappingID:         "mapping-1",
		RemoteIDAttribute: "Shib-Identity-Provider",
	}
	actual, err := federation.CreateProtocol(context.TODO(), client.ServiceClient(fakeServer), "ACME", "saml2", createOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedProtocol, actual)
}

func TestGetProtocol(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME/protocols/saml2", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, protocolOutput)
	})

	actual, err := federation.GetProtocol(context.TODO(), client.ServiceClient(fakeServer), "ACME", "saml2").Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedProtocol, actual)
}

func TestUpdateProtocol(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME/protocols/saml2", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPatch)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"protocol": {
				"mapping_id": "mapping-2",
				"remote_id_attribute": "HTTP_OIDC_ISS"
			}
		}`)
		fmt.Fprint(w, updatedProtocolOutput)
	})

	remoteIDAttribute := "HTTP_OIDC_ISS"
	updateOpts := federation.UpdateProtocolOpts{
		MappingID:         "mapping-2",
		RemoteIDAttribute: &remoteIDAttribute,
	}
	updated, err := federation.UpdateProtocol(context.TODO(), client.ServiceClient(fakeServer), "ACME", "saml2", updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "saml2", updated.ID)
	th.CheckEquals(t, "mapping-2", updated.MappingID)
	th.CheckEquals(t, (*string)(nil), updated.RemoteIDAttribute)
}

func TestDeleteProtocol(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/identity_providers/ACME/protocols/saml2", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodDelete)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		w.WriteHeader(http.StatusNoContent)
	})

	err := federation.DeleteProtocol(context.TODO(), client.ServiceClient(fakeServer), "ACME", "saml2").ExtractErr()
	th.AssertNoErr(t, err)
}

func TestProtocolCreateOptsValidation(t *testing.T) {
	_, err := (federation.CreateProtocolOpts{}).ToProtocolCreateMap()
	th.AssertErr(t, err)
}

func TestProtocolUpdateOptsValidation(t *testing.T) {
	remoteIDAttribute := "HTTP_OIDC_ISS"
	_, err := (federation.UpdateProtocolOpts{RemoteIDAttribute: &remoteIDAttribute}).ToProtocolUpdateMap()
	th.AssertErr(t, err)
}

const serviceProviderOutput = `
{
	"service_provider": {
		"auth_url": "https://example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
		"description": "Remote Service Provider",
		"enabled": true,
		"id": "ACME",
		"links": {
			"self": "https://example.com/v3/OS-FEDERATION/service_providers/ACME"
		},
		"relay_state_prefix": "ss:mem:",
		"sp_url": "https://example.com/Shibboleth.sso/SAML2/ECP"
	}
}`
const updatedServiceProviderOutput = `
{
	"service_provider": {
		"auth_url": "https://new.example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
		"description": "Updated Service Provider",
		"enabled": false,
		"id": "ACME",
		"links": {
			"self": "https://example.com/v3/OS-FEDERATION/service_providers/ACME"
		},
		"relay_state_prefix": "ss:temp:",
		"sp_url": "https://new.example.com/Shibboleth.sso/SAML2/ECP"
	}
}`

var expectedServiceProvider = &federation.ServiceProvider{
	AuthURL:     "https://example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
	Description: ptr.To("Remote Service Provider"),
	Enabled:     true,
	ID:          "ACME",
	Links: map[string]any{
		"self": "https://example.com/v3/OS-FEDERATION/service_providers/ACME",
	},
	RelayStatePrefix: ptr.To("ss:mem:"),
	SPURL:            "https://example.com/Shibboleth.sso/SAML2/ECP",
}

func TestListServiceProviders(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/service_providers", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "Accept", "application/json")
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestFormValues(t, r, map[string]string{
			"enabled": "true",
			"id":      "ACME",
		})
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{
			"service_providers": [{
				"auth_url": "https://example.com/auth",
				"description": null,
				"enabled": true,
				"id": "ACME",
				"links": {
					"self": "https://example.com/v3/OS-FEDERATION/service_providers/ACME"
				},
				"relay_state_prefix": null,
				"sp_url": "https://example.com/sp"
			}],
			"links": {"next": null, "previous": null}
		}`)
	})

	listOpts := federation.ListServiceProvidersOpts{
		ID:      "ACME",
		Enabled: gophercloud.Enabled,
	}
	allPages, err := federation.ListServiceProviders(client.ServiceClient(fakeServer), listOpts).AllPages(context.TODO())
	th.AssertNoErr(t, err)
	serviceProviders, err := federation.ExtractServiceProviders(allPages)
	th.AssertNoErr(t, err)
	th.AssertEquals(t, 1, len(serviceProviders))
	th.CheckEquals(t, "https://example.com/auth", serviceProviders[0].AuthURL)
	th.CheckEquals(t, (*string)(nil), serviceProviders[0].Description)
	th.CheckEquals(t, true, serviceProviders[0].Enabled)
	th.CheckEquals(t, "ACME", serviceProviders[0].ID)
	th.CheckDeepEquals(t, map[string]any{
		"self": "https://example.com/v3/OS-FEDERATION/service_providers/ACME",
	}, serviceProviders[0].Links)
	th.CheckEquals(t, (*string)(nil), serviceProviders[0].RelayStatePrefix)
	th.CheckEquals(t, "https://example.com/sp", serviceProviders[0].SPURL)
}

func TestCreateServiceProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/service_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPut)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"service_provider": {
				"auth_url": "https://example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
				"description": "Remote Service Provider",
				"enabled": true,
				"relay_state_prefix": "ss:mem:",
				"sp_url": "https://example.com/Shibboleth.sso/SAML2/ECP"
			}
		}`)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, serviceProviderOutput)
	})

	createRelayStatePrefix := "ss:mem:"
	createOpts := federation.CreateServiceProviderOpts{
		AuthURL:          "https://example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
		Description:      "Remote Service Provider",
		Enabled:          gophercloud.Enabled,
		RelayStatePrefix: &createRelayStatePrefix,
		SPURL:            "https://example.com/Shibboleth.sso/SAML2/ECP",
	}
	actual, err := federation.CreateServiceProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME", createOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedServiceProvider, actual)
}

func TestGetServiceProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/service_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodGet)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestHeader(t, r, "Accept", "application/json")
		fmt.Fprint(w, serviceProviderOutput)
	})

	actual, err := federation.GetServiceProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME").Extract()
	th.AssertNoErr(t, err)
	th.CheckDeepEquals(t, expectedServiceProvider, actual)
}

func TestUpdateServiceProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/service_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodPatch)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		th.TestJSONRequest(t, r, `{
			"service_provider": {
				"auth_url": "https://new.example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
				"description": "Updated Service Provider",
				"enabled": false,
				"relay_state_prefix": "ss:temp:",
				"sp_url": "https://new.example.com/Shibboleth.sso/SAML2/ECP"
			}
		}`)
		fmt.Fprint(w, updatedServiceProviderOutput)
	})

	authURL := "https://new.example.com/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth"
	description := "Updated Service Provider"
	relayStatePrefix := "ss:temp:"
	spURL := "https://new.example.com/Shibboleth.sso/SAML2/ECP"
	updateOpts := federation.UpdateServiceProviderOpts{
		AuthURL:          &authURL,
		Description:      &description,
		Enabled:          gophercloud.Disabled,
		RelayStatePrefix: &relayStatePrefix,
		SPURL:            &spURL,
	}
	updated, err := federation.UpdateServiceProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME", updateOpts).Extract()
	th.AssertNoErr(t, err)
	th.CheckEquals(t, authURL, updated.AuthURL)
	th.AssertTrue(t, updated.Description != nil)
	th.CheckEquals(t, description, *updated.Description)
	th.CheckEquals(t, false, updated.Enabled)
	th.AssertTrue(t, updated.RelayStatePrefix != nil)
	th.CheckEquals(t, relayStatePrefix, *updated.RelayStatePrefix)
	th.CheckEquals(t, spURL, updated.SPURL)
}

func TestDeleteServiceProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/OS-FEDERATION/service_providers/ACME", func(w http.ResponseWriter, r *http.Request) {
		th.TestMethod(t, r, http.MethodDelete)
		th.TestHeader(t, r, "X-Auth-Token", client.TokenID)
		w.WriteHeader(http.StatusNoContent)
	})

	err := federation.DeleteServiceProvider(context.TODO(), client.ServiceClient(fakeServer), "ACME").ExtractErr()
	th.AssertNoErr(t, err)
}

func TestServiceProviderUpdateOptsEmptyFields(t *testing.T) {
	actual, err := (federation.UpdateServiceProviderOpts{}).ToServiceProviderUpdateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{"service_provider": {}}`, actual)

	description := ""
	relayStatePrefix := ""
	opts := federation.UpdateServiceProviderOpts{
		Description:      &description,
		RelayStatePrefix: &relayStatePrefix,
	}
	actual, err = opts.ToServiceProviderUpdateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{
		"service_provider": {
			"description": null,
			"relay_state_prefix": ""
		}
	}`, actual)
}

func TestServiceProviderCreateOptsValidation(t *testing.T) {
	_, err := (federation.CreateServiceProviderOpts{}).ToServiceProviderCreateMap()
	th.AssertErr(t, err)
}

func TestServiceProviderCreateOptsRelayStatePrefix(t *testing.T) {
	opts := federation.CreateServiceProviderOpts{
		AuthURL: "https://example.com/auth",
		SPURL:   "https://example.com/sp",
	}
	actual, err := opts.ToServiceProviderCreateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{"service_provider":{"auth_url":"https://example.com/auth","sp_url":"https://example.com/sp"}}`, actual)

	emptyPrefix := ""
	opts.RelayStatePrefix = &emptyPrefix
	actual, err = opts.ToServiceProviderCreateMap()
	th.AssertNoErr(t, err)
	th.AssertJSONEquals(t, `{"service_provider":{"auth_url":"https://example.com/auth","sp_url":"https://example.com/sp","relay_state_prefix":""}}`, actual)
}
