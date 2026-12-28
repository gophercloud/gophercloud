package testing

import (
	"context"
	"fmt"
	"net/http"
	"testing"

	"github.com/gophercloud/gophercloud/v2"
	"github.com/gophercloud/gophercloud/v2/auth"
	"github.com/gophercloud/gophercloud/v2/openstack"
	th "github.com/gophercloud/gophercloud/v2/testhelper"
)

const ID = "0123456789"

func TestAuthenticatedClientV3(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
			{
				"versions": {
					"values": [
						{
							"status": "stable",
							"id": "v3.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						},
						{
							"status": "stable",
							"id": "v2.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						}
					]
				}
			}
		`, fakeServer.Endpoint()+"v3/", fakeServer.Endpoint()+"v2.0/")
	})

	fakeServer.Mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Subject-Token", ID)
		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `{ "token": { "expires_at": "2013-02-02T18:30:59.000000Z" } }`)
	})

	options := auth.AuthOptionsV3{
		AuthURL: fakeServer.Endpoint(),
		Auth: auth.V3PasswordOpts{
			Username:       "me",
			Password:       "secret",
			UserDomainName: "default",
			Scope:          &auth.Scope{ProjectName: "project", ProjectDomainName: "default"},
		},
	}
	client, err := openstack.AuthenticatedClient(context.TODO(), options)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, ID, client.TokenID)
}

func TestAuthOptionsEC2ReauthenticatesThroughServiceProvider(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	requestCount := 0
	fakeServer.Mux.HandleFunc("/v3/ec2tokens", func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		th.TestMethod(t, r, http.MethodPost)
		th.TestHeader(t, r, "X-Auth-Token", "service-token")
		w.Header().Set("X-Subject-Token", fmt.Sprintf("ec2-token-%d", requestCount))
		w.WriteHeader(http.StatusOK)
		fmt.Fprint(w, `{"token":{"methods":["ec2credential"],"expires_at":"2030-12-01T12:00:00Z","issued_at":"2030-12-01T11:00:00Z","user":{"id":"user-id","name":"user"},"project":{"id":"project-id","name":"project"}}}`)
	})

	serviceProvider, err := openstack.NewClient(fakeServer.Endpoint())
	th.AssertNoErr(t, err)
	serviceProvider.SetToken("service-token")
	options := auth.AuthOptionsEC2{
		ServiceProvider: serviceProvider,
		AuthURL:         fakeServer.Endpoint(),
		Auth: auth.EC2TokenOpts{
			Access:      "access",
			Signature:   "signature",
			AllowReauth: true,
		},
	}

	provider, err := openstack.AuthenticatedClient(context.TODO(), options)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "ec2-token-1", provider.TokenID)
	th.CheckEquals(t, "service-token", serviceProvider.TokenID)
	if provider.ReauthFunc == nil {
		t.Fatal("expected ReauthFunc")
	}

	th.AssertNoErr(t, provider.ReauthFunc(context.TODO()))
	th.CheckEquals(t, "ec2-token-2", provider.TokenID)
	th.CheckEquals(t, "service-token", serviceProvider.TokenID)
	th.CheckEquals(t, 2, requestCount)
}

func TestAuthenticatedClientV2(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
			{
				"versions": {
					"values": [
						{
							"status": "experimental",
							"id": "v3.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						},
						{
							"status": "stable",
							"id": "v2.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						}
					]
				}
			}
		`, fakeServer.Endpoint()+"v3/", fakeServer.Endpoint()+"v2.0/")
	})

	fakeServer.Mux.HandleFunc("/v2.0/tokens", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `
			{
				"access": {
					"token": {
						"id": "01234567890",
						"expires": "2014-10-01T10:00:00.000000Z"
					},
					"serviceCatalog": [
						{
							"name": "Cloud Servers",
							"type": "compute",
							"endpoints": [
								{
									"tenantId": "t1000",
									"publicURL": "https://compute.north.host.com/v1/t1000",
									"internalURL": "https://compute.north.internal/v1/t1000",
									"region": "North",
									"versionId": "1",
									"versionInfo": "https://compute.north.host.com/v1/",
									"versionList": "https://compute.north.host.com/"
								},
								{
									"tenantId": "t1000",
									"publicURL": "https://compute.north.host.com/v1.1/t1000",
									"internalURL": "https://compute.north.internal/v1.1/t1000",
									"region": "North",
									"versionId": "1.1",
									"versionInfo": "https://compute.north.host.com/v1.1/",
									"versionList": "https://compute.north.host.com/"
								}
							],
							"endpoints_links": []
						},
						{
							"name": "Cloud Files",
							"type": "object-store",
							"endpoints": [
								{
									"tenantId": "t1000",
									"publicURL": "https://storage.north.host.com/v1/t1000",
									"internalURL": "https://storage.north.internal/v1/t1000",
									"region": "North",
									"versionId": "1",
									"versionInfo": "https://storage.north.host.com/v1/",
									"versionList": "https://storage.north.host.com/"
								},
								{
									"tenantId": "t1000",
									"publicURL": "https://storage.south.host.com/v1/t1000",
									"internalURL": "https://storage.south.internal/v1/t1000",
									"region": "South",
									"versionId": "1",
									"versionInfo": "https://storage.south.host.com/v1/",
									"versionList": "https://storage.south.host.com/"
								}
							]
						}
					]
				}
			}
		`)
	})

	options := auth.AuthOptionsV2{
		AuthURL: fakeServer.Endpoint(),
		Auth: auth.V2PasswordOpts{
			Username: "me",
			Password: "secret",
		},
	}
	client, err := openstack.AuthenticatedClient(context.TODO(), options)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "01234567890", client.TokenID)
}

func TestIdentityAdminV3Client(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	fakeServer.Mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, `
			{
				"versions": {
					"values": [
						{
							"status": "stable",
							"id": "v3.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						},
						{
							"status": "stable",
							"id": "v2.0",
							"links": [
								{ "href": "%s", "rel": "self" }
							]
						}
					]
				}
			}
		`, fakeServer.Endpoint()+"v3/", fakeServer.Endpoint()+"v2.0/")
	})

	fakeServer.Mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Add("X-Subject-Token", ID)

		w.WriteHeader(http.StatusCreated)
		fmt.Fprint(w, `
	{
    "token": {
        "audit_ids": ["VcxU2JYqT8OzfUVvrjEITQ", "qNUTIJntTzO1-XUk5STybw"],
        "catalog": [
            {
                "endpoints": [
                    {
                        "id": "39dc322ce86c4111b4f06c2eeae0841b",
                        "interface": "public",
                        "region": "RegionOne",
                        "url": "http://localhost:5000"
                    },
                    {
                        "id": "ec642f27474842e78bf059f6c48f4e99",
                        "interface": "internal",
                        "region": "RegionOne",
                        "url": "http://localhost:5000"
                    },
                    {
                        "id": "c609fc430175452290b62a4242e8a7e8",
                        "interface": "admin",
                        "region": "RegionOne",
                        "url": "http://localhost:35357"
                    }
                ],
                "id": "4363ae44bdf34a3981fde3b823cb9aa2",
                "type": "identity",
                "name": "keystone"
            }
        ],
        "expires_at": "2013-02-27T18:30:59.999999Z",
        "is_domain": false,
        "issued_at": "2013-02-27T16:30:59.999999Z",
        "methods": [
            "password"
        ],
        "project": {
            "domain": {
                "id": "1789d1",
                "name": "example.com"
            },
            "id": "263fd9",
            "name": "project-x"
        },
        "roles": [
            {
                "id": "76e72a",
                "name": "admin"
            },
            {
                "id": "f4f392",
                "name": "member"
            }
        ],
        "service_providers": [
            {
                "auth_url":"https://example.com:5000/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
                "id": "sp1",
                "sp_url": "https://example.com:5000/Shibboleth.sso/SAML2/ECP"
            },
            {
                "auth_url":"https://other.example.com:5000/v3/OS-FEDERATION/identity_providers/acme/protocols/saml2/auth",
                "id": "sp2",
                "sp_url": "https://other.example.com:5000/Shibboleth.sso/SAML2/ECP"
            }
        ],
        "user": {
            "domain": {
                "id": "1789d1",
                "name": "example.com"
            },
            "id": "0ca8f6",
            "name": "Joe",
            "password_expires_at": "2016-11-06T15:32:17.000000"
        }
    }
}
	`)
	})

	options := auth.AuthOptionsV3{
		AuthURL: fakeServer.Endpoint(),
		Auth: auth.V3PasswordOpts{
			Username:     "me",
			Password:     "secret",
			UserDomainID: "12345",
			Scope:        &auth.Scope{ProjectName: "project", ProjectDomainName: "default"},
		},
	}
	pc, err := openstack.AuthenticatedClient(context.TODO(), options)
	th.AssertNoErr(t, err)
	sc, err := openstack.NewIdentityV3(context.TODO(), pc, gophercloud.EndpointOpts{
		Availability: gophercloud.AvailabilityAdmin,
	})
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "http://localhost:35357/v3/", sc.Endpoint)
}

func testAuthenticatedClientV3Fails(t *testing.T, endpoint string) {
	options := auth.AuthOptionsV3{
		AuthURL: endpoint,
		Auth: auth.V3PasswordOpts{
			Username:       "me",
			Password:       "secret",
			UserDomainName: "default",
		},
	}
	_, err := openstack.AuthenticatedClient(context.TODO(), options)
	if err == nil {
		t.Fatal("expected error but call succeeded")
	}
}

func testAuthenticatedClientV2Fails(t *testing.T, endpoint string) {
	options := auth.AuthOptionsV2{
		AuthURL: endpoint,
		Auth: auth.V2PasswordOpts{
			Username:   "me",
			Password:   "secret",
			TenantName: "default",
		},
	}
	_, err := openstack.AuthenticatedClient(context.TODO(), options)
	if err == nil {
		t.Fatal("expected error but call succeeded")
	}
}

func TestAuthenticatedClientV3Fails(t *testing.T) {
	testAuthenticatedClientV3Fails(t, "http://bad-address.example.com/v3")
}

func TestAuthenticatedClientV2Fails(t *testing.T) {
	testAuthenticatedClientV2Fails(t, "http://bad-address.example.com/v2.0")
}

func TestServiceClientResourceBase(t *testing.T) {
	type newClientFunc func(context.Context, *gophercloud.ProviderClient, gophercloud.EndpointOpts) (*gophercloud.ServiceClient, error)

	services := []struct {
		name      string
		newClient newClientFunc
		version   string
	}{
		{"BareMetalV1", openstack.NewBareMetalV1, "v1"},
		{"NetworkV2", openstack.NewNetworkV2, "v2.0"},
		{"DNSV2", openstack.NewDNSV2, "v2"},
		{"ImageV2", openstack.NewImageV2, "v2"},
		{"MetricV1", openstack.NewMetricV1, "api/v1"},
		{"KeyManagerV1", openstack.NewKeyManagerV1, "v1"},
		{"ReservationV1", openstack.NewReservationV1, "v1"},
	}

	for _, svc := range services {
		endpoints := []struct {
			name     string
			endpoint string
			expected string
		}{
			{
				name:     "unversioned endpoint",
				endpoint: "http://example.com:1234/",
				expected: "http://example.com:1234/" + svc.version + "/",
			},
			{
				name:     "unversioned endpoint with path",
				endpoint: "http://example.com/service/",
				expected: "http://example.com/service/" + svc.version + "/",
			},
			{
				name:     "versioned endpoint",
				endpoint: "http://example.com:1234/" + svc.version + "/",
				expected: "http://example.com:1234/" + svc.version + "/",
			},
			{
				name:     "versioned endpoint with path",
				endpoint: "http://example.com/service/" + svc.version + "/",
				expected: "http://example.com/service/" + svc.version + "/",
			},
			{
				name:     "path segment ending with version",
				endpoint: "http://example.com/foo" + svc.version + "/",
				expected: "http://example.com/foo" + svc.version + "/" + svc.version + "/",
			},
		}

		for _, ep := range endpoints {
			t.Run(svc.name+"/"+ep.name, func(t *testing.T) {
				pc := &gophercloud.ProviderClient{
					EndpointLocator: func(context.Context, gophercloud.EndpointOpts) (string, error) {
						return ep.endpoint, nil
					},
				}

				sc, err := svc.newClient(context.TODO(), pc, gophercloud.EndpointOpts{})
				th.AssertNoErr(t, err)
				th.CheckEquals(t, ep.endpoint, sc.Endpoint)
				th.CheckEquals(t, ep.expected, sc.ResourceBaseURL())
			})
		}
	}
}

func TestReauthRefreshesCatalogAndKeepsCustomEndpointLocator(t *testing.T) {
	fakeServer := th.SetupHTTP()
	defer fakeServer.Teardown()

	requestCount := 0
	fakeServer.Mux.HandleFunc("/v3/auth/tokens", func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Add("X-Subject-Token", fmt.Sprintf("token-%d", requestCount))
		w.WriteHeader(http.StatusCreated)
		fmt.Fprintf(w, `{"token":{"expires_at":"2030-12-01T12:00:00Z","catalog":[{"type":"object-store","name":"swift","endpoints":[{"interface":"public","region":"RegionOne","url":"http://swift-%d.example.com/"}]}]}}`, requestCount)
	})

	options := auth.AuthOptionsV3{
		AuthURL: fakeServer.Endpoint() + "v3/",
		Auth: auth.V3PasswordOpts{
			Username:       "me",
			Password:       "secret",
			UserDomainName: "default",
			Scope:          &auth.Scope{ProjectName: "project", ProjectDomainName: "default"},
			AllowReauth:    true,
		},
	}
	endpointOpts := gophercloud.EndpointOpts{Type: "object-store", Region: "RegionOne"}

	// The default locator follows the catalog of the current token.
	client, err := openstack.AuthenticatedClient(context.TODO(), options)
	th.AssertNoErr(t, err)
	endpoint, err := client.EndpointLocator(context.TODO(), endpointOpts)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "http://swift-1.example.com/", endpoint)

	th.AssertNoErr(t, client.ReauthFunc(context.TODO()))
	th.CheckEquals(t, "token-2", client.Token())
	endpoint, err = client.EndpointLocator(context.TODO(), endpointOpts)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "http://swift-2.example.com/", endpoint)

	// SetToken clears the AuthResult, so the first token's catalog is used.
	client.SetToken("manual-token")
	endpoint, err = client.EndpointLocator(context.TODO(), endpointOpts)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "http://swift-1.example.com/", endpoint)

	// A locator installed by the caller is still in place after a reauth.
	client.EndpointLocator = func(context.Context, gophercloud.EndpointOpts) (string, error) {
		return "http://custom.example.com/", nil
	}
	th.AssertNoErr(t, client.ReauthFunc(context.TODO()))
	th.CheckEquals(t, "token-3", client.Token())
	endpoint, err = client.EndpointLocator(context.TODO(), endpointOpts)
	th.AssertNoErr(t, err)
	th.CheckEquals(t, "http://custom.example.com/", endpoint)
}
